import Vue from 'vue'
import Router from 'vue-router'
import Layout from '@/layout/index.vue'
Vue.use(Router)
let routers = [
	{ path: '/login', component: () => import('@/layout/login') },
	{ path: '/404', component: () => import('@/layout/404') },
	{ path: '/401', component: () => import('@/layout/401') },
	{
		path: '/home',
		component: Layout,
		meta: { title: '首页', icon: 'el-icon-s-home', auth: '首页' },
		children: [
			{
				path: '',
				component: () => import('../../views/Home/index'),
				meta: { title: '首页', icon: 'el-icon-s-home', auth: '首页', affix: true },
			},
		],
	},
	{
		path: '/merchant',
		component: Layout,
		meta: { title: '商户管理', icon: 'el-icon-office-building', auth: '商户管理' },
		children: [
			{
				path: 'list',
				component: () => import('../../views/Merchant/index'),
				meta: { title: '商户列表', icon: 'el-icon-s-shop', auth: '商户列表' },
			},
		],
	},
	{
		path: '/system',
		component: Layout,
		meta: { title: '系统管理', icon: 'el-icon-s-tools', auth: '系统管理' },
		children: [
			{
				path: 'role',
				component: () => import('../../views/System/Role/index'),
				meta: { title: '角色管理', icon: 'el-icon-set-up', auth: '角色管理' },
			},
			{
				path: 'account',
				component: () => import('../../views/System/User/index'),
				meta: { title: '账号管理', icon: 'el-icon-document', auth: '账号管理' },
			},
			{
				path: 'log',
				component: () => import('../../views/System/Log/index'),
				meta: { title: '系统日志', icon: 'el-icon-notebook-1', auth: '系统日志' },
			}
		],
	}
]

const createRouter = () => {
	return new Router({
		scrollBehavior: () => ({ y: 0 }),
		routes: routers,
	})
}
const router = createRouter()
export function getRouters() {
	return routers
}
export default router
