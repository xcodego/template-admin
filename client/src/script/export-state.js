export const EXPORT_ID_KEY = 'websocket_export_id_zefnuk'
export const EXPORT_PENDING_KEY = 'websocket_export_pending_zefnuk'

// 导出状态按标签页隔离，避免 A 页导出时 B 页也弹出 loading；同页刷新仍可恢复
const exportStorage = sessionStorage

// 清理旧版 localStorage 残留，防止升级后其它标签页误读
localStorage.removeItem(EXPORT_ID_KEY)
localStorage.removeItem(EXPORT_PENDING_KEY)

export function storeExportId(id) {
	if (id) {
		exportStorage.setItem(EXPORT_ID_KEY, id)
	}
}

export function getStoredExportId() {
	return exportStorage.getItem(EXPORT_ID_KEY)
}

export function clearStoredExportId() {
	exportStorage.removeItem(EXPORT_ID_KEY)
}

export function markExportPending() {
	exportStorage.setItem(EXPORT_PENDING_KEY, String(Date.now()))
}

export function clearExportPending() {
	exportStorage.removeItem(EXPORT_PENDING_KEY)
}

export function getExportPendingStartedAt() {
	const value = exportStorage.getItem(EXPORT_PENDING_KEY)
	return value ? Number(value) : 0
}

export function hasExportPending() {
	return !!exportStorage.getItem(EXPORT_PENDING_KEY)
}
