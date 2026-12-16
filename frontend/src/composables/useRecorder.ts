import { onUnmounted, ref } from 'vue'

const MAX_SECONDS = 30 * 60

/** Microphone recording, kept in memory only. */
export function useRecorder() {
  const recording = ref(false)
  const seconds = ref(0)
  const audio = ref<Blob | null>(null)

  let recorder: MediaRecorder | null = null
  let timer: ReturnType<typeof setInterval> | undefined
  let wakeLock: WakeLockSentinel | null = null

  let starting = false
  let disposed = false

  async function start() {
    // Only available on HTTPS (or localhost).
    if (!navigator.mediaDevices?.getUserMedia) throw new Error('insecure')
    if (starting || recording.value) return // a double tap would open two microphones
    starting = true
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      const release = () => stream.getTracks().forEach((t) => t.stop())
      // The screen may have been left while the permission prompt was open.
      if (disposed) return release()
      try {
        const mimeType = ['audio/webm;codecs=opus', 'audio/mp4'].find((t) => MediaRecorder.isTypeSupported(t))
        // Low bitrate: speech stays clear and 30 minutes fit under the upload limit.
        recorder = new MediaRecorder(stream, { mimeType, audioBitsPerSecond: 32_000 })
        const chunks: Blob[] = []
        recorder.ondataavailable = (e) => chunks.push(e.data)
        recorder.onstop = () => {
          audio.value = new Blob(chunks, { type: recorder!.mimeType })
          release()
          recording.value = false
          clearInterval(timer)
          wakeLock?.release()
        }
        recorder.start(1000)
      } catch (e) {
        release()
        throw e
      }
      audio.value = null
      seconds.value = 0
      recording.value = true
      timer = setInterval(() => ++seconds.value >= MAX_SECONDS && stop(), 1000)
      // A locked iPhone screen stops the microphone: keep it on while recording.
      wakeLock = await navigator.wakeLock?.request('screen').catch(() => null)
    } finally {
      starting = false
    }
  }

  function stop() {
    if (recorder?.state === 'recording') recorder.stop()
  }
  onUnmounted(() => {
    disposed = true
    stop()
  })

  return { recording, seconds, audio, start, stop }
}
