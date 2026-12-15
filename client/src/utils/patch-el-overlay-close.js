import Element from 'element-ui'

// Element UI Dialog / MessageBox 默认用 wrapper 的 click.self 关闭。
// 弹窗内按下、移到遮罩松开时也会触发关闭；改为仅按下和松开都在遮罩上才关闭。

const Dialog = Element.Dialog
const originalMounted = Dialog.mounted
const originalBeforeDestroy = Dialog.beforeDestroy

Dialog.methods = Object.assign({}, Dialog.methods, {
	handleDialogMouseDown(e) {
		this.__dialogMouseDownOnWrapper = e.target === this.$el
	},
	handleWrapperClick() {
		if (!this.closeOnClickModal) return
		if (!this.__dialogMouseDownOnWrapper) return
		this.handleClose()
	},
})

Dialog.mounted = function (...args) {
	if (typeof originalMounted === 'function') {
		originalMounted.apply(this, args)
	}
	this.__dialogMouseDownOnWrapper = false
	this.$el.addEventListener('mousedown', this.handleDialogMouseDown)
}

Dialog.beforeDestroy = function (...args) {
	if (this.$el) {
		this.$el.removeEventListener('mousedown', this.handleDialogMouseDown)
	}
	if (typeof originalBeforeDestroy === 'function') {
		originalBeforeDestroy.apply(this, args)
	}
}

let mouseDownOnMessageBoxMask = false

document.addEventListener(
	'mousedown',
	(e) => {
		mouseDownOnMessageBoxMask = !!(
			e.target &&
			e.target.classList &&
			e.target.classList.contains('el-message-box__wrapper')
		)
	},
	true
)

document.addEventListener(
	'click',
	(e) => {
		if (
			e.target &&
			e.target.classList &&
			e.target.classList.contains('el-message-box__wrapper') &&
			!mouseDownOnMessageBoxMask
		) {
			e.stopImmediatePropagation()
		}
	},
	true
)
