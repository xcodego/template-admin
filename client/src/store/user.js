import request from '../script/request'
import moment from 'moment'
import store from '@/script/store'
const state = {
	userinfo: JSON.parse(sessionStorage.getItem('userinfo') || '{}'),
}
const mutations = {
	SET_USERINFO: (state, userinfo) => {
		sessionStorage.setItem('userinfo', JSON.stringify(userinfo))
		localStorage.setItem('merchant_id', userinfo.merchant_id)
		state.userinfo = userinfo
	},
}
const actions = {
	login({ commit }, data) {
		return new Promise((resolve, reject) => {
			request.post('/AdminUserLogin', data).then((userinfo) => {
				userinfo.LoginTime = moment(userinfo.LoginTime).format('YYYY-MM-DD HH:mm:ss')
				sessionStorage.setItem('x-token', userinfo.token)
				commit('SET_USERINFO', userinfo)
				store.dispatch('tagsView/resetAllViews')
				resolve()
			}).catch((e) => {
				reject(e)
			})
		})
	},
}
export default {
	namespaced: true,
	state,
	mutations,
	actions,
}
