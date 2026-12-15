/**
 * 将未声明 passive 的滚动类事件默认设为 passive，消除 Chrome
 * [Violation] Added non-passive event listener 警告。
 * Element UI 2.x / ECharts 等库会注册 mousewheel、touchmove 等监听。
 */
;(function () {
	if (typeof window === 'undefined' || !window.EventTarget) return

	let supportsPassive = false
	try {
		const opts = Object.defineProperty({}, 'passive', {
			get() {
				supportsPassive = true
			},
		})
		window.addEventListener('test-passive', null, opts)
		window.removeEventListener('test-passive', null, opts)
	} catch (e) {
		return
	}
	if (!supportsPassive) return

	const BLOCKING_EVENTS = new Set([
		'mousewheel',
		'wheel',
		'DOMMouseScroll',
		'touchstart',
		'touchmove',
	])

	const rawAdd = EventTarget.prototype.addEventListener

	EventTarget.prototype.addEventListener = function (type, listener, options) {
		let opts = options
		if (BLOCKING_EVENTS.has(type)) {
			if (opts == null) {
				opts = { passive: true }
			} else if (typeof opts === 'boolean') {
				opts = { capture: opts, passive: true }
			} else if (typeof opts === 'object' && opts.passive === undefined) {
				opts = Object.assign({}, opts, { passive: true })
			}
		}
		return rawAdd.call(this, type, listener, opts)
	}
})()
