import Cookies from 'js-cookie'
import request from '../script/request'
let state = {
	sidebar: {
		opened: Cookies.get('sidebarStatus') ? !!+Cookies.get('sidebarStatus') : true,
		withoutAnimation: false,
	},
	origin_auth: [],
	auth: {},
	options: JSON.parse(sessionStorage.getItem('options') || '{}'),
}

state.options.merchants = state.options.merchants || []

function flattenAuth(list, path = '', result = {}) {
	for (const item of list) {
		const currentPath = path ? `${path}.${item.name}` : item.name
		if ('auth' in item) {
			result[currentPath] = item.auth
		}
		if (item.children) {
			flattenAuth(item.children, currentPath, result)
		}
	}
	return result
}

const mutations = {
	TOGGLE_SIDEBAR: (state) => {
		state.sidebar.opened = !state.sidebar.opened
		state.sidebar.withoutAnimation = false
		if (state.sidebar.opened) {
			Cookies.set('sidebarStatus', 1)
		} else {
			Cookies.set('sidebarStatus', 0)
		}
	},
	SET_OPTIONS: (state, options) => {
		// options.admin = localStorage.getItem('merchant_id') == "admin"
		let merchantId = localStorage.getItem('merchant_id')
		try {
			const raw = sessionStorage.getItem('userinfo')
			if (raw) {
				const u = JSON.parse(raw)
				if (u.merchant_id != null && u.merchant_id !== '') {
					merchantId = u.merchant_id
				}
			}
		} catch (e) {}
		options.admin = merchantId == 'admin'
		options.merchants_all = []
		options.merchants_admin = []
		options.merchants_all = options.merchants
		options.merchants_admin = [{ key: 'admin', value: '总后台' }].concat(options.merchants || [])
		for (let i in options.user_amount_log_enum) {
			options.user_amount_log_enum[i].key = Number(options.user_amount_log_enum[i].key)
		}
		if (Array.isArray(options.user_transfer_log_enum)) {
			for (let i in options.user_transfer_log_enum) {
				options.user_transfer_log_enum[i].key = Number(options.user_transfer_log_enum[i].key)
			}
		}
		for (let i in options.transfer_type_enum) {
			options.transfer_type_enum[i].id = Number(options.transfer_type_enum[i].id)
		}
		sessionStorage.setItem('options', JSON.stringify(options))
		state.options = options
	},
	SET_AUTH: (state, auth) => {
		let authData = auth
		if (typeof authData === 'string') {
			try {
				authData = JSON.parse(authData)
			} catch (e) {
				authData = []
			}
		}
		if (!Array.isArray(authData)) authData = []
		state.origin_auth = authData
		state.auth = flattenAuth(authData)
	},
}
const actions = {
	toggleSideBar({ commit }) {
		commit('TOGGLE_SIDEBAR')
	},
	setOptions({ commit }, options) {
		commit('SET_OPTIONS', options)
	},
	setAuth({ commit }, auth) {
		commit('SET_AUTH', auth)
	},
	refreshOptions({ commit }) {
		return request.post('/v1/Options', {}, { noloading: true }).then((options) => {
			commit('SET_OPTIONS', options)
			return options
		})
	},
}
export default {
	namespaced: true,
	state,
	mutations,
	actions,
}
