import axios from 'axios'
import { MessageBox, Message, Loading } from 'element-ui'
import router from './router'
import { isExportActive } from '@/script/export-loading'


const service = axios.create({
	baseURL: '/api',
	timeout: 120000,
})

let loading

function normalizeApiUrl(url) {
	if (!url) return '/v1/'
	if (url.startsWith('/v1/')) return url
	return '/v1' + (url.startsWith('/') ? url : '/' + url)
}

service.interceptors.request.use(
	(config) => {
		config.headers['x-token'] = sessionStorage.getItem('x-token') || ''
		return config
	},
	(error) => {
		return Promise.reject(error)
	}
)

service.interceptors.response.use(
	(response) => {
		if (loading) loading.close()
		const res = response.data
		if (res.code != 0) {
			const dataStr = res.data instanceof Object
				? JSON.stringify(res.data)
				: (res.data || '')
			// code 4：权限不足；code 3 且 token 失效：需重新登录
			const isPermissionDenied = res.code == 4
				|| (typeof res.data === 'string' && res.data.startsWith('权限不足'))
			const shouldLogout = !isPermissionDenied
				&& res.code == 3
				&& (res.data === 'token已过期' || res.data === 'token不存在')

			const tip = dataStr || res.msg || '请求失败'
			sessionStorage.removeItem('ret')
			Message({ type: 'error', message: tip })

			if (shouldLogout) {
				sessionStorage.removeItem('userinfo')
				sessionStorage.removeItem('x-token')
				sessionStorage.removeItem('ret')
				router.push('/login')
			}
			return Promise.reject(new Error(tip))
		} else {
			return res.data
		}
	},
	(error, b) => {
		if (loading) loading.close()
		if (error.response.status == 500) {
			sessionStorage.removeItem('ret')
			Message({ type: 'error', message: 'http status 500' })
		} else if (error.response.status == 404) {
			sessionStorage.removeItem('ret')
			Message({ type: 'error', message: 'http status 404' })
		} else if (error.response.status == 504) {
			sessionStorage.removeItem('ret')
			Message({ type: 'error', message: 'http status 504' })
		}else {
			let msg = error.response.data.msg + ' ' + error.response.status
			if (error.response.data.data) {
				let d = ''
				if (error.response.data.data instanceof Object) {
					d = JSON.stringify(error.response.data.data)
				} else {
					d = error.response.data.data
				}
				msg += ' ' + d
			}
			sessionStorage.removeItem('ret')
			Message({ type: 'error', message: msg })
		}
		return Promise.reject(error)
	}
)

async function getGoogleCode() {
	try {
		let ret = await MessageBox.prompt('请输入谷歌验证码', '身份验证', {
			confirmButtonText: '确定',
			cancelButtonText: '取消',
			inputPattern: /\S+/,
			inputErrorMessage: '请输入谷歌验证码',
		})
		const code = (ret.value || '').trim()
		if (!code) {
			sessionStorage.removeItem('ret')
			Message({ type: 'error', message: '请输入谷歌验证码' })
			return null
		}
		sessionStorage.setItem('ret', code)
		return code
	} catch (e) {
		sessionStorage.removeItem('ret')
	}
	return null
}

export default {
	async post(url, data, options = {}) {
		url = normalizeApiUrl(url)
		for (let key in data) {
			if (data[key] === null) {
				delete data[key]
			}
		}
		let googlecode
		options.loading = !options.noloading
		// 登录前无 Options；其余接口只看 verify_apis（api.yaml @验证码）。
		let needGoogle = url === '/v1/AdminUserLogin'
		if (!needGoogle) {
			try {
				const opts = JSON.parse(sessionStorage.getItem('options') || '{}')
				const verifyApis = opts.verify_apis || []
				needGoogle = verifyApis.indexOf(url) >= 0
			} catch (e) {}
		}
		if (needGoogle) {
			googlecode = await getGoogleCode()
			if (!googlecode) {
				return new Promise((resolve, reject) => {
					reject()
				})
			}
		}
		const showLoading = options.loading && !isExportActive()
		if (showLoading) {
			if (loading) loading.close()
			loading = Loading.service({ lock: true, spinner: 'el-icon-loading', background: 'rgba(0, 0, 0, 0.7)' })
		}
		return new Promise((resolve, reject) => {
			let req = {}
			req.url = url
			req.data = data
			req.method = 'POST'
			if (googlecode) req.headers = { 'Verify-Code': googlecode }
			service(req)
				.then((data) => {
					if (showLoading) if (loading) loading.close()
					// 验证码只用一次，避免残留导致登录页按钮被短路。
					if (googlecode) sessionStorage.removeItem('ret')
					resolve(data)
				})
				.catch((e) => {
					if (showLoading) if (loading) loading.close()
					sessionStorage.removeItem('ret')
					reject(e)
				})
		})
	},
}
