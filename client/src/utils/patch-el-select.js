import Element from 'element-ui'

// 有值时将清空按钮渲染进 DOM，显隐由 CSS .el-select:hover 控制
const Select = Element.Select
Select.computed = Object.assign({}, Select.computed, {
	showClose() {
		const hasValue = this.multiple
			? Array.isArray(this.value) && this.value.length > 0
			: this.value !== undefined && this.value !== null && this.value !== ''
		return this.clearable && !this.selectDisabled && hasValue
	},
})
