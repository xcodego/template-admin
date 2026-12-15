/** 商户多选：把 collapse-tags 的 +(n-1) 同步为已选总数 */

function syncMerchantSelectCount(vm) {
	if (!vm || !vm.$el || !vm.$el.classList.contains('filter-merchant-select')) return
	const total = Array.isArray(vm.selected) ? vm.selected.length : 0
	vm.$el.setAttribute('data-count', String(total))
	if (total <= 1) return
	const textEl = vm.$el.querySelector(
		'.el-select__tags > span > .el-tag:nth-child(2) .el-select__tags-text'
	)
	if (textEl && textEl.textContent !== `+ ${total}`) {
		textEl.textContent = `+ ${total}`
	}
}

function bindSelectWatch(vm) {
	if (!vm || vm.__merchantCountBound) return
	vm.__merchantCountBound = true
	vm.$watch(
		() => (Array.isArray(vm.selected) ? vm.selected.length : 0),
		() => {
			// 先同步一次，再 nextTick 兜底（等 DOM 标签渲染完）
			syncMerchantSelectCount(vm)
			vm.$nextTick(() => syncMerchantSelectCount(vm))
		},
		{ immediate: true }
	)
}

/**
 * 在 Vue.use(Element) 之前调用，给 Select 打补丁
 * @param {object} Select Element.Select 组件
 */
export function patchFilterMerchantSelect(Select) {
	if (!Select || Select.__merchantCountPatched) return
	Select.__merchantCountPatched = true

	const rawMounted = Select.mounted
	Select.mounted = function (...args) {
		if (typeof rawMounted === 'function') rawMounted.apply(this, args)
		this.$nextTick(() => bindSelectWatch(this))
	}

	const rawUpdated = Select.updated
	Select.updated = function (...args) {
		if (typeof rawUpdated === 'function') rawUpdated.apply(this, args)
		syncMerchantSelectCount(this)
	}
}

/** @deprecated 保留空实现，避免旧引用报错 */
export function bindFilterMerchantSelectCount() {}
