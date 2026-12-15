import { mapGetters } from 'vuex'
import options from '@/script/options'
export default {
	extends: options,
	data() {
		return {
			data: {
			},
		}
	},
	props: {
		show: {
			type: Boolean,
			default: false,
		},
		prop_data: {
			type: Object,
			default: () => {
				return {}
			},
		},
	},
	computed: {
		visable: {
			get: function () {
				return this.show
			},
			set: function (val) {
				this.$emit('update:show', val)
			},
		},
	},
	mounted() {
		this.init_data = JSON.parse(JSON.stringify(this.data))
	},
	methods: {
		handleCommit() {
			this.commitData((closedialog) => {
				this.visable = !closedialog
				this.$emit('getTableData')
			})
		},
		handleOpen() {
			if (this.onOpen) this.onOpen()
		},
		getMap(arr) {
			let map = {}
			for (let i = 0; i < arr.length; i++) {
				map[arr[i].id] = arr[i].name
			}
			return map
		},
	},
}
