import { ref, shallowRef } from 'vue'

/** 조회 하나의 상태. 늦게 온 이전 응답은 버린다. 다시 불러올 때 이전 내용을 남긴다. */
export function useLoad<T>(fetcher: () => Promise<T>) {
  const data = shallowRef<T>()
  const error = shallowRef<unknown>()
  const loading = ref(false)
  let seq = 0

  async function load() {
    const mine = ++seq
    loading.value = true
    error.value = undefined
    try {
      const result = await fetcher()
      if (mine === seq) data.value = result
    } catch (e) {
      if (mine === seq) {
        data.value = undefined
        error.value = e
      }
    } finally {
      if (mine === seq) loading.value = false
    }
  }
  return { data, error, loading, load }
}
