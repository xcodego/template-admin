import moment from 'moment-timezone'
import { mapGetters } from 'vuex'
export default {
	computed: {
		...mapGetters(['options', 'auth', 'userinfo']),
	},
	methods: {
		IsMerchant() {
			return this.userinfo.merchant_id != 1
		},
		HasPermission(name) {
			return this.auth[name] == 1
		},
		hasAuth(module, page, action) {
			return this.HasPermission(`${module}.${page}.${action}`)
		},
		MyNumber(value, decimal = 2) {
			if (!value || value == '') return "0"
			if (Number(value) == 0) return '0'
			let r = Math.pow(10, decimal)
			return Math.round(Number(value) * r) / r
		},
		changeNumber(value, decimal = 2) {
			if (value === null || value === undefined || value === '') return '0';
			const num = Number(value);
			if (Number.isNaN(num)) return '0';
			const r = Math.pow(10, decimal);
			// 截取小数点后指定位数，不四舍五入
			const truncated = Math.trunc(num * r) / r;
			let fixed = truncated.toFixed(decimal);
			return fixed.replace(/\.0+$/, '').replace(/(\.\d*?[1-9])0+$/, '$1');
		},
		// changeNumber(value, decimal = 2) {
		// 	if (value === null || value === undefined || value === '') return '0';
		// 	const num = Number(value);
		// 	if (Number.isNaN(num)) return '0';
		// 	const r = Math.pow(10, decimal);
		// 	// 修正处理，确保不会因为浮点精度导致误差漏掉分位
		// 	const rounded = Math.round((num + Number.EPSILON) * r) / r;
		// 	return String(rounded)
		// 		.replace(/\.0+$/, '') // 去掉结尾的".00"
		// 		.replace(/(\.\d*[1-9])0+$/, '$1'); // 去掉结尾多余的0
		// },
		TimeFormat(value) {
			if (!value || value == '' || value == '0001-01-01T00:00:00Z') return '--'
			return moment(value).tz('Asia/Shanghai').format('YYYY-MM-DD HH:mm:ss')
		},
		DateFormat(value) {
			if (!value || value == '') return ''
			return moment(value).tz('Asia/Shanghai').format('YYYY-MM-DD')
		},
		MonthFormat(value) {
			if (!value || value == '') return ''
			return moment(value).tz('Asia/Shanghai').format('YYYY-MM')
		},
		StateYesNo(value) {
			for (let i in this.options.state_yesno) {
				if (`${this.options.state_yesno[i].key}` == `${value}`) {
					return this.options.state_yesno[i].value
				}
			}
			return `${value}`
		},
		StateEnum(value) {
			return this.StateDisableEnable(value)
		},
		StateDisableEnable(value) {
			for (let i in this.options.state_disableenable) {
				if (`${this.options.state_disableenable[i].key}` == `${value}`) {
					return this.options.state_disableenable[i].value
				}
			}
			return `${value}`
		},
		StateClass(value) {
			if (Number(value) == Number(1)) {
				return 'green'
			}
			return 'red'
		},
		UserAmountLogEnum(value) {
			const name = this.getOptionName(this.options.user_amount_log_enum, value, null)
			return name != null ? name : `${value}`
		},
		UserTransferLogEnum(value) {
			const name = this.getOptionName(this.options.user_transfer_log_enum, value, null)
			return name != null ? name : `${value}`
		},
		optionItemId(item) {
			if (!item) return ''
			return item.key != null ? item.key : item.id
		},
		optionItemName(item) {
			if (!item) return ''
			return item.value != null ? item.value : item.name
		},
		getOptionName(list, value, fallback = '--') {
			const options = list || []
			for (let i = 0; i < options.length; i++) {
				const item = options[i]
				if (`${this.optionItemId(item)}` === `${value}`) {
					return this.optionItemName(item)
				}
			}
			return value
		},
		mapGameOptions(games) {
			return (games || []).map((game) => ({
				id: this.optionItemId(game),
				name: this.optionItemName(game),
			}))
		},
		mapMerchantOptions(merchants) {
			return (merchants || []).map((item) => ({
				id: this.optionItemId(item),
				name: this.optionItemName(item),
			}))
		},
		getMerchantName(value) {
			return this.getOptionName(this.options.merchants, value)
		},
		getGameName(value) {
			return this.getOptionName(this.options.games, value)
		},
		TransferTypeEnum(value) {
			let options = this.options.transfer_type_enum || []
			for (let i in options) {
				if (`${options[i].id}` == `${value}`) {
					return options[i].name
				}
			}
			return `${value}`
		},
		TransferStateEnum(value) {
			let options = this.options.transfer_state_enum || []
			for (let i in options) {
				if (`${options[i].id}` == `${value}`) {
					return options[i].name
				}
			}
			return `${value}`
		},
		TransferStateClass(value) {
			if (Number(value) == Number(3)) {
				return 'red'
			}
			return ''
		},
		Merchant(value) {
			const name = this.getOptionName(this.options.merchants, value, null)
			return name != null ? name : `${value}`
		},
		Game(value) {
			const name = this.getOptionName(this.options.games, value, null)
			return name != null ? name : `${value}`
		},
		GameNameEnum(value) {
			let options = this.options.game_name_enum || []
			for (let i in options) {
				if (`${options[i].id}` == `${value}`) {
					return options[i].name
				}
			}
			return `${value}`
		}
	},
}
