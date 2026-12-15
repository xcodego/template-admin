import Vue from 'vue'
import Vuex from 'vuex'
Vue.use(Vuex)
const modulesFiles = require.context('../store', true, /\.js$/)
const modules = modulesFiles.keys().reduce((modules, modulePath) => {
	const moduleName = modulePath.replace(/^\.\/(.*)\.\w+$/, '$1')
	const value = modulesFiles(modulePath)
	modules[moduleName] = value.default
	return modules
}, {})
const getters = {
	sidebar: (state) => state.app.sidebar,
	userinfo: (state) => state.user.userinfo,
	options: (state) => state.app.options,
	auth: (state) => state.app.auth,
	origin_auth: (state) => state.app.origin_auth,
}
export const store = new Vuex.Store({
	modules,
	getters,
})
export default store
