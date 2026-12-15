import './script/passive-events-patch'
import Cookies from 'js-cookie'
import Element from 'element-ui'
import '@/utils/patch-el-overlay-close'
import request from '@/script/request'
import router from './script/router'
import store from './script/store'
import { canAccessRoute } from '@/script/permission'
import { patchFilterMerchantSelect } from '@/script/fix-merchant-select-count'
import Vue from 'vue'
import App from './App'
import { resumePendingExport } from '@/script/export-loading'
import md5 from 'js-md5'
import moment from 'moment'
import qrcode from 'vue-qrcode-directive'

import 'normalize.css/normalize.css'
import './styles/element-variables.scss'
import '@/styles/index.scss'
import './icons'


Vue.prototype.$moment = moment
Vue.prototype.$md5 = md5
Vue.prototype.$post = request.post

let loaded = false

router.beforeEach(async (to, from, next) => {
	let token = sessionStorage.getItem('x-token')
	if (!loaded && token && token != '' && to.path != '/login' && to.path != '/') {
		loaded = true
		let options = await request.post('/v1/Options', {})
		await store.dispatch('app/setOptions', options)
		let auth = await request.post('/v1/AdminUserAuth', {})
		await store.dispatch('app/setAuth', auth.role_data)
	}
	loaded = true
	document.title = '管理后台'
	if (to.path == '/login') return next()
	if (to.path == '/') return next(`/login`)
	if (!token || token == '') return next(`/login`)
	if (to.path == '/system') return next(`/system/role`)
	if (to.path == '/home' || (to.meta && to.meta.auth === '首页')) return next()
	if (!canAccessRoute(to, store.getters.origin_auth)) return next('/401')
	return next()
})
Vue.use(qrcode)

Element.TableColumn.props.showOverflowTooltip = { type: Boolean, default: true }
patchFilterMerchantSelect(Element.Select)
Vue.use(Element, {
	size: Cookies.get('size') || 'medium',
})

Vue.config.productionTip = false
const app = new Vue({
	el: '#app',
	router,
	store,
	render: (h) => h(App),
})

router.afterEach(() => {
	resumePendingExport(app)
})


// pm2 start npm --name kgame-admin-vue -- run mdev

