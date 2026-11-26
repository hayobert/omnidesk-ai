import dayjs from 'dayjs'

// 文件大小统一格式化；mbDigits 用于兼容历史页面的 MB 精度。
export function formatBytes(bytes: number, mbDigits = 1): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(mbDigits)} MB`
}

export function formatDate(value?: string | null, fallback = '—'): string {
  return value ? dayjs(value).format('YYYY-MM-DD') : fallback
}

export function formatDateTime(value?: string | null, fallback = '—'): string {
  return value ? dayjs(value).format('YYYY-MM-DD HH:mm:ss') : fallback
}
