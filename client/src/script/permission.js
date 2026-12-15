export function hasPageViewPermission(pageNode) {
	if (!pageNode || !Array.isArray(pageNode.children)) return false
	return pageNode.children.some((action) => action.name === '查看' && action.auth === 1)
}

export function hasViewPermission(moduleAuth, pageAuth, authData) {
	if (!moduleAuth || !pageAuth) return true
	if (moduleAuth == '首页' || pageAuth == '首页') return true
	if (!Array.isArray(authData) || authData.length === 0) return false
	for (let k in authData) {
		if (authData[k].name == moduleAuth) {
			for (let l in authData[k].children) {
				if (authData[k].children[l].name == pageAuth) {
					return hasPageViewPermission(authData[k].children[l])
				}
			}
		}
	}
	return false
}

export function canAccessRoute(to, authData) {
	if (!to.matched || to.matched.length === 0) return true
	const authed = to.matched.filter((r) => r.meta && r.meta.auth)
	if (authed.length === 0) return true
	const leaf = authed[authed.length - 1]
	const parent = authed.length > 1 ? authed[authed.length - 2] : null
	const pageAuth = leaf.meta.auth
	const moduleAuth = parent ? parent.meta.auth : pageAuth
	return hasViewPermission(moduleAuth, pageAuth, authData)
}

export function filterAuthRoutes(routes, authData) {
	return buildMenusFromAuth(routes, authData)
}

/** 按 AdminUserAuth 返回的权限树顺序生成侧边栏菜单；路由只负责提供组件与路径。 */
export function buildMenusFromAuth(routes, authData) {
	const routeByAuth = {}
	const childByModuleAndAuth = {}
	for (const route of routes) {
		if (!route.meta || !route.meta.auth) continue
		routeByAuth[route.meta.auth] = route
		const childMap = {}
		if (Array.isArray(route.children)) {
			for (const child of route.children) {
				if (child.meta && child.meta.auth) {
					childMap[child.meta.auth] = child
				}
			}
		}
		childByModuleAndAuth[route.meta.auth] = childMap
	}

	const final_routes = []
	// 首页不依赖权限树，登录后始终可见。
	const homeRoute = routeByAuth['首页']
	if (homeRoute) {
		final_routes.push(homeRoute)
	}
	if (!Array.isArray(authData) || authData.length === 0) {
		return final_routes
	}
	for (const module of authData) {
		if (!module || !module.name) continue
		if (module.name === '首页') {
			continue
		}

		const route = routeByAuth[module.name]
		if (!route || !Array.isArray(module.children)) continue

		const childMap = childByModuleAndAuth[module.name] || {}
		const item = {
			path: route.path,
			component: route.component,
			meta: route.meta,
			children: [],
		}
		for (const page of module.children) {
			if (!page || !page.name) continue
			const childRoute = childMap[page.name]
			if (childRoute && hasPageViewPermission(page)) {
				item.children.push(childRoute)
			}
		}
		if (item.children.length > 0) {
			final_routes.push(item)
		}
	}
	return final_routes
}

/** 按 router.js 配置顺序排序接口返回的权限树 */
export function sortAuthTreeByRouter(authTree, routes) {
	if (!Array.isArray(authTree)) return authTree

	const moduleOrder = {}
	const pageOrder = {}
	let moduleIndex = 0

	for (const route of routes) {
		if (!route.meta || !route.meta.auth) continue
		const moduleName = route.meta.auth
		moduleOrder[moduleName] = moduleIndex++
		pageOrder[moduleName] = {}
		if (Array.isArray(route.children)) {
			let pageIndex = 0
			for (const child of route.children) {
				if (child.meta && child.meta.auth) {
					pageOrder[moduleName][child.meta.auth] = pageIndex++
				}
			}
		}
	}

	const sorted = [...authTree].sort((a, b) => {
		const aOrder = moduleOrder[a.name] !== undefined ? moduleOrder[a.name] : Number.MAX_SAFE_INTEGER
		const bOrder = moduleOrder[b.name] !== undefined ? moduleOrder[b.name] : Number.MAX_SAFE_INTEGER
		return aOrder - bOrder
	})

	for (const item of sorted) {
		if (Array.isArray(item.children) && pageOrder[item.name]) {
			const order = pageOrder[item.name]
			item.children.sort((a, b) => {
				const aOrder = order[a.name] !== undefined ? order[a.name] : Number.MAX_SAFE_INTEGER
				const bOrder = order[b.name] !== undefined ? order[b.name] : Number.MAX_SAFE_INTEGER
				return aOrder - bOrder
			})
		}
	}

	return sorted
}
