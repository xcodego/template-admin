import {
	storeExportId,
	getStoredExportId,
	clearStoredExportId,
	markExportPending,
	clearExportPending,
	getExportPendingStartedAt,
	hasExportPending,
} from '@/script/export-state'

export const EXPORT_LOADING_TEXT = '文件导出中，请稍候......'

const EXPORT_OVERLAY_ID = 'export-loading-overlay'
const EXPORT_WS_RECONNECT_DELAY = 3000
const EXPORT_WS_HEARTBEAT_INTERVAL = 5000
const EXPORT_API_TIMEOUT = 120000

let exportWs = null
let exportHeartbeat = null
let exportReconnectTimer = null
let exportWsManualClose = false
let exportPendingTimer = null

export function isExportActive() {
	return !!(getStoredExportId() || hasExportPending())
}

function clearExportPendingTimer() {
	if (exportPendingTimer) {
		clearTimeout(exportPendingTimer)
		exportPendingTimer = null
	}
}

function ensureExportOverlay() {
	let overlay = document.getElementById(EXPORT_OVERLAY_ID)
	if (overlay) return overlay

	overlay = document.createElement('div')
	overlay.id = EXPORT_OVERLAY_ID
	overlay.className = 'export-loading-overlay'
	overlay.innerHTML = [
		'<div class="export-loading-overlay__panel">',
		'  <i class="el-icon-loading export-loading-overlay__icon"></i>',
		'  <p class="export-loading-overlay__text"></p>',
		'</div>',
	].join('')
	document.body.appendChild(overlay)
	return overlay
}

export function showExportLoading() {
	clearExportPendingTimer()
	markExportPending()
	const overlay = ensureExportOverlay()
	const textEl = overlay.querySelector('.export-loading-overlay__text')
	if (textEl) {
		textEl.textContent = EXPORT_LOADING_TEXT
	}
	overlay.style.display = 'flex'
}

export function hideExportLoading() {
	clearExportPendingTimer()
	clearExportPending()
	const overlay = document.getElementById(EXPORT_OVERLAY_ID)
	if (overlay) {
		overlay.style.display = 'none'
	}
}

function getExportWsUrl() {
	if (window.location.hostname === 'localhost') {
		return 'wss://admin.zefnuk.com/api/v1/Export'
	}
	return (window.location.protocol === 'https:' ? 'wss://' : 'ws://') + window.location.host + '/api/v1/Export'
}

function clearExportReconnectTimer() {
	if (exportReconnectTimer) {
		clearTimeout(exportReconnectTimer)
		exportReconnectTimer = null
	}
}

function closeExportWebSocket() {
	clearExportReconnectTimer()
	exportWsManualClose = true
	if (exportHeartbeat) {
		clearInterval(exportHeartbeat)
		exportHeartbeat = null
	}
	if (exportWs) {
		exportWs.close()
		exportWs = null
	}
}

export function connectExportWebSocket(exportId, vm) {
	if (!exportId) return

	storeExportId(exportId)
	showExportLoading()
	closeExportWebSocket()
	exportWsManualClose = false

	const ws = new WebSocket(getExportWsUrl())
	exportWs = ws

	ws.onopen = function () {
		ws.send(JSON.stringify({ id: exportId }))
		exportHeartbeat = setInterval(() => {
			if (ws.readyState === WebSocket.OPEN) {
				ws.send(JSON.stringify({ action: 'heartbeat', id: exportId }))
			}
		}, EXPORT_WS_HEARTBEAT_INTERVAL)
	}

	ws.onmessage = function (event) {
		let data
		try {
			data = JSON.parse(event.data)
		} catch (e) {
			clearStoredExportId()
		    closeExportWebSocket()
		    hideExportLoading()
			vm.$message.error('解析WebSocket返回的data失败,请联系技术开发处理')
			return
		}
		if (data && data.file) {
			if (typeof data.file === 'string' && data.file.includes('error')) {
				const errorMsg = data.file.split('error:')[1] ? data.file.split('error:')[1].trim() : '未知错误'
				if (vm && vm.$message) {
					vm.$message.error(errorMsg)
				}
				clearStoredExportId()
				closeExportWebSocket()
				hideExportLoading()
			} else {
				const url = window.location.origin + '/api/v1/Download/' + encodeURIComponent(data.file)
				const link = document.createElement('a')
				link.href = url
				link.download = data.file
				document.body.appendChild(link)
				link.click()
				link.remove()
				clearStoredExportId()
				closeExportWebSocket()
				hideExportLoading()
				if (vm && vm.$message) {
					vm.$message.success('导出成功')
				}
			}
		}
	}

	ws.onerror = function (err) {
		hideExportLoading()
		clearStoredExportId()
		closeExportWebSocket()
		if (vm && vm.$message) {
			vm.$message.error('websocket 连接失败,请联系技术开发处理')
		}
		console.error('WebSocket error', err)
		
	}

	ws.onclose = function () {
		if (exportHeartbeat) {
			clearInterval(exportHeartbeat)
			exportHeartbeat = null
		}
		exportWs = null
		if (!exportWsManualClose && getStoredExportId()) {
			clearExportReconnectTimer()
			exportReconnectTimer = setTimeout(() => {
				connectExportWebSocket(getStoredExportId(), vm)
			}, EXPORT_WS_RECONNECT_DELAY)
		} else if (!getStoredExportId()) {
			hideExportLoading()
		}
	}
}

function schedulePendingExportTimeout() {
	clearExportPendingTimer()
	const startedAt = getExportPendingStartedAt()
	const elapsed = startedAt ? Date.now() - startedAt : 0
	const remaining = Math.max(0, EXPORT_API_TIMEOUT - elapsed)
	exportPendingTimer = setTimeout(() => {
		if (!getStoredExportId() && hasExportPending()) {
			hideExportLoading()
		}
	}, remaining)
}

export function resumePendingExport(vm) {
	if (!isExportActive()) return

	const exportId = getStoredExportId()
	showExportLoading()

	if (exportId) {
		if (!exportWs || exportWs.readyState === WebSocket.CLOSED) {
			connectExportWebSocket(exportId, vm)
		}
		return
	}

	schedulePendingExportTimeout()
}
