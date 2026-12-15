import { Message } from 'element-ui'
import moment from 'moment'
import { isArray } from '@/script/utils'
import options from '@/script/options'
import {
	showExportLoading,
	hideExportLoading,
	connectExportWebSocket,
} from '@/script/export-loading'
import { getStoredExportId, storeExportId } from '@/script/export-state'

// chmod -R a+x node_modules
export default {
	extends: options,
	computed: {
		pageModuleAuth() {
			const matched = this.$route && this.$route.matched
				? this.$route.matched.filter((r) => r.meta && r.meta.auth)
				: []
			if (matched.length === 0) return { module: '', page: '' }
			const leaf = matched[matched.length - 1]
			const parent = matched.length > 1 ? matched[matched.length - 2] : null
			return {
				module: parent ? parent.meta.auth : leaf.meta.auth,
				page: leaf.meta.auth,
			}
		},
		canPageExport() {
			const { module, page } = this.pageModuleAuth
			return !!(module && page && this.hasAuth(module, page, '导出'))
		},
		canPageSummary() {
			const { module, page } = this.pageModuleAuth
			return !!(module && page && this.hasAuth(module, page, '汇总'))
		},
		canPageEdit() {
			const { module, page } = this.pageModuleAuth
			return !!(module && page && this.hasAuth(module, page, '修改'))
		},
		canPageView() {
			const { module, page } = this.pageModuleAuth
			return !!(module && page && this.hasAuth(module, page, '查看'))
		},
		canPageAdd() {
			const { module, page } = this.pageModuleAuth
			return !!(module && page && this.hasAuth(module, page, '新增'))
		},
		canPageDelete() {
			const { module, page } = this.pageModuleAuth
			return !!(module && page && this.hasAuth(module, page, '删除'))
		},
		canPageChangeVerify() {
			const { module, page } = this.pageModuleAuth
			return !!(module && page && this.hasAuth(module, page, '修改验证码'))
		},
	},
	data() {
		return {
			pagination: true,
			table_hight: 670,
			filters: {},
			page: 1,
			page_size: 20,
			page_sizes: [10, 20, 50, 100],
			total: 0,
			table_data: [],
			Export: 0,
			columnpicker: false,
			column: {},
			dialog0: {
				show: false,
				title: '',
				edit: false,
				add: false,
				dlg: false,
				readonly: false,
				item: {},
			},
			dialog1: {
				show: false,
				title: '',
				edit: false,
				add: false,
				dlg: false,
				item: {},
			},
			dialog2: {
				show: false,
				title: '',
				edit: false,
				add: false,
				dlg: false,
				item: {},
			},
			dialog3: {
				show: false,
				title: '',
				edit: false,
				add: false,
				dlg: false,
				item: {},
			},
			dialog4: {
				show: false,
				title: '',
				edit: false,
				add: false,
				dlg: false,
				item: {},
			},
			dialog5: {
				show: false,
				title: '',
				edit: false,
				add: false,
				dlg: false,
				item: {},
			},
			dialog6: {
				show: false,
				title: '',
				edit: false,
				add: false,
				dlg: false,
				item: {},
			},
			dialog7: {
				show: false,
				title: '',
				edit: false,
				add: false,
				dlg: false,
				item: {},
			},
			dialog8: {
				show: false,
				title: '',
				edit: false,
				add: false,
				dlg: false,
				item: {},
			},
			dialog9: {
				show: false,
				title: '',
				edit: false,
				add: false,
				dlg: false,
				item: {},
			},
		}
	},
	created() { },
	mounted() {
		this._tableResizeHandler = () => this.syncTableLayout()
		window.addEventListener('resize', this._tableResizeHandler)
	},
	activated() {
		this.syncTableLayout()
	},
	beforeDestroy() {
		if (this._tableResizeHandler) {
			window.removeEventListener('resize', this._tableResizeHandler)
		}
		if (this._restoreExportPost) {
			this._restoreExportPost()
		}
	},
	watch: {
		'filters.DateTimeRange'(val) {
			this.normalizeDateRange('DateTimeRange', val)
		},
		'filters.LoginDateTimeRange'(val) {
			this.normalizeDateRange('LoginDateTimeRange', val)
		},
		'filters.DateRange'(val) {
			this.normalizeDateRange('DateRange', val)
		},
		filters: {
			deep: true,
			handler() {
				this.pagination = false;
				this.page = 1;
			}
		},
		table_data() {
			this.syncTableLayout()
		},
		canPageSummary() {
			this.syncTableLayout()
		},
	},
	methods: {
		syncTableLayout(retry = 0) {
			this.$nextTick(() => {
				const middle = this.$refs.table_middle
				if (!middle) return
				const height = middle.clientHeight || middle.offsetHeight
				if (height > 0) {
					this.table_hight = height
				} else if (retry < 5) {
					requestAnimationFrame(() => this.syncTableLayout(retry + 1))
					return
				}
				const tableVm = middle.querySelector('.el-table')?.__vue__
				if (tableVm && typeof tableVm.doLayout === 'function') {
					tableVm.doLayout()
					this.$nextTick(() => {
						tableVm.doLayout()
						requestAnimationFrame(() => tableVm.doLayout())
					})
				}
			})
		},
		normalizeDateRange(key, val) {
			if (!isArray(val) || val.length !== 2 || !val[0] || !val[1]) return
			const start = moment(val[0])
			const end = moment(val[1])
			if (!start.isValid() || !end.isValid()) return
			const isMidnight = (m) =>
				m.hours() === 0 && m.minutes() === 0 && m.seconds() === 0
			if (!isMidnight(end)) return
			let fixedEndMoment
			if (end.isSameOrBefore(start)) {
				fixedEndMoment = start.clone().hour(23).minute(59).second(59)
			} else {
				fixedEndMoment = end.clone().hour(23).minute(59).second(59)
			}
			const fixedEnd =
				typeof val[1] === 'string'
					? fixedEndMoment.format('YYYY-MM-DD HH:mm:ss')
					: fixedEndMoment.toDate()
			this.$set(this.filters, key, [val[0], fixedEnd])
		},
		formatDateRangeForApi(startVal, endVal) {
			const start_time = moment(startVal).format('YYYY-MM-DD HH:mm:ss')
			// 页面展示闭区间，后端要求前闭后开：结束时间 +1 秒（23:59:59 → 次日 00:00:00）
			const end_time = moment(endVal).add(1, 'second').format('YYYY-MM-DD HH:mm:ss')
			return { start_time, end_time }
		},
		formatDateRangeForApiDay(startVal, endVal) {
			const start_time = moment(startVal).format('YYYY-MM-DD')
			const end_time = moment(endVal).format('YYYY-MM-DD')
			return { start_time, end_time }
		},
		PageChange(page) {
			this.page = page
			this.getTableData()
		},
		PageSizeChange(page_size) {
			this.page = 1
			this.page_size = page_size
			this.getTableData()
		},
		// total 为 0 时不更新分页总数，页码保持不变
		applyListTotal(result) {
			const total = Number(result?.total) || 0
			if (total > 0) {
				this.total = total
			}
		},
		_restoreExportPost() {
			if (this._exportOrigPost) {
				this.$post = this._exportOrigPost
				this._exportOrigPost = null
			}
		},
		_patchExportPost() {
			this._restoreExportPost()
			const vm = this
			const origPost = this.$post
			vm._exportPostStarted = false
			vm._exportOrigPost = origPost
			vm.$post = function (url, data, options = {}) {
				const opts = vm.export === 1 ? { ...options, noloading: true } : options
				const promise = origPost.call(this, url, data, opts)
				if (vm.export !== 1 || vm._exportPostStarted) {
					return promise
				}
				vm._exportPostStarted = true
				return promise.catch((err) => {
					hideExportLoading()
					vm.export = 0
					vm._restoreExportPost()
					return Promise.reject(err)
				})
			}
		},
		_finishExport(result) {
			if (result && result.export && typeof result.export === 'string' && result.export.includes('.xlsx')) {
				const url = window.location.origin + '/api/v1/Download/' + encodeURIComponent(result.export)
				const link = document.createElement('a')
				link.href = url
				link.download = result.export
				document.body.appendChild(link)
				link.click()
				link.remove()
				hideExportLoading()
				this.$message.success('导出成功')
				return
			}

			// 优先用接口返回的 export id，否则用 sessionStorage 缓存 id（同页刷新后继续导出）
			const useExportId = result && result.export ? result.export : getStoredExportId()
			if (useExportId && !useExportId.includes('.xlsx')) {
				storeExportId(useExportId)
				connectExportWebSocket(useExportId, this)
			} else if (!useExportId) {
				hideExportLoading()
				this.$message.error('未获取到有效的导出ID，无法建立 WebSocket 连接')
			}
		},
		handleQuery(event) {
			if (event === 1) {
				if (!this.canPageExport) {
					this.$message.error('没有导出权限')
					return
				}
				showExportLoading()
				this.export = 1
				this._patchExportPost()
				let exportCallbackCalled = false
				this.getTableData((result) => {
					exportCallbackCalled = true
					this._restoreExportPost()
					this._finishExport(result)
				})
				this.$nextTick(() => {
					if (!exportCallbackCalled && !this._exportPostStarted) {
						hideExportLoading()
						this.export = 0
						this._restoreExportPost()
					}
				})
			} else {
				this.export = 0
				this.page = 1
				this.getTableData(() => {
					this.pagination = true;
				})
			}
		},
		handleDialog(index) {
			this[`dialog${index}`].dlg = true
			this[`dialog${index}`].add = false
			this[`dialog${index}`].edit = false
			this[`dialog${index}`].show = true
		},
		handleAdd(index, item) {
			this[`dialog${index}`].dlg = false
			this[`dialog${index}`].add = true
			this[`dialog${index}`].edit = false
			this[`dialog${index}`].item = {}
			this[`dialog${index}`].parent = item
			this.AddItem(
				index,
				(title) => {
					this[`dialog${index}`].title = title
					this[`dialog${index}`].show = true
				},
				this[`dialog${index}`].parent
			)
		},
		handleEdit(item, index) {
			if (!item) return
			this[`dialog${index}`].dlg = false
			this[`dialog${index}`].add = false
			this[`dialog${index}`].edit = true
			this[`dialog${index}`].item = JSON.parse(JSON.stringify(item))
			this.ModifyItem(
				index,
				(title) => {
					this[`dialog${index}`].title = title
					this[`dialog${index}`].show = true
				},
				this[`dialog${index}`].item
			)
		},
		handleDelete(item, index) {
			this.DeleteItem(item, index)
		},
		getQueryData(v) {
			let retdata = {}
			retdata.page = this.page
			retdata.page_size = this.page_size
			let data = JSON.parse(JSON.stringify(this.filters))
			for (let i in data) {
				if (data[i] != null) {
					if (i == 'DateRange' && isArray(data[i])) {
						const range = this.formatDateRangeForApi(data[i][0], data[i][1])
						retdata['start_time'] = range.start_time
						retdata['end_time'] = range.end_time
					}
					else if (i == 'DateTimeDayRange' && isArray(data[i])) {
						const range = this.formatDateRangeForApiDay(data[i][0], data[i][1])
						retdata['start_time'] = range.start_time
						retdata['end_time'] = range.end_time
					}
					else if (i == 'DateTimeRange' && isArray(data[i])) {
						const range = this.formatDateRangeForApi(data[i][0], data[i][1])
						retdata['start_time'] = range.start_time
						retdata['end_time'] = range.end_time
					}
					else if (i == 'LoginDateTimeRange' && isArray(data[i])) {
						const range = this.formatDateRangeForApi(data[i][0], data[i][1])
						retdata['login_start_time'] = range.start_time
						retdata['login_end_time'] = range.end_time
					}
					else if (i === 'merchant_ids' && isArray(data[i]) && data[i].length) {
						retdata.merchant_ids = data[i].map((id) => +id)
					}
					else {
						if (typeof data[i] == 'string' && data[i] == '') continue
						retdata[i] = data[i]
					}
				}
			}
			retdata.export = this.export == 1 ? 1 : 0
			return retdata
		},
		copy(data) {
			let oInput = document.createElement('input')
			oInput.value = `${data}`
			document.body.appendChild(oInput)
			oInput.select()
			document.execCommand('copy')
			oInput.remove()
			Message({ type: 'success', message: '复制成功' })
		},
		selectColumn() {
			this.columnpicker = true
		},
		setColumn(data) {
			for (let i in data) {
				this.column[i] = data[i]
			}
			let key = `column_${this.$vnode.key}`
			localStorage.setItem(key, JSON.stringify(this.column))
		}
	},
}
