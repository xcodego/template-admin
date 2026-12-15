const SK_VISITED = 'tagsView_visited'
const SK_CACHED = 'tagsView_cached'

function load(key) {
	try {
		return JSON.parse(sessionStorage.getItem(key) || '[]')
	} catch (e) {
		return []
	}
}

function save(key, data) {
	try {
		sessionStorage.setItem(key, JSON.stringify(data))
	} catch (e) {}
}

/** 路由对象转纯 JSON，避免循环引用存不进去 */
function toTag(view) {
	const meta = view.meta || {}
	return {
		fullPath: view.fullPath || view.path,
		path: view.path,
		name: view.name,
		query: view.query || {},
		meta: { title: meta.title, affix: meta.affix, noCache: meta.noCache },
		title: view.title || meta.title || 'no-name',
	}
}

const state = {
	visitedViews: load(SK_VISITED),
	cachedViews: load(SK_CACHED),
}

const persist = (state) => {
	save(SK_VISITED, state.visitedViews)
	save(SK_CACHED, state.cachedViews)
}

const mutations = {
	ADD_VISITED_VIEW: (state, view) => {
		const tag = toTag(view)
		if (state.visitedViews.some((v) => v.path === tag.path)) return
		state.visitedViews.push(tag)
		persist(state)
	},
	ADD_CACHED_VIEW: (state, view) => {
		if (!view.name || state.cachedViews.includes(view.name)) return
		if (!view.meta || !view.meta.noCache) {
			state.cachedViews.push(view.name)
			persist(state)
		}
	},
	DEL_VISITED_VIEW: (state, view) => {
		const i = state.visitedViews.findIndex((v) => v.path === view.path)
		if (i > -1) state.visitedViews.splice(i, 1)
		persist(state)
	},
	DEL_CACHED_VIEW: (state, view) => {
		const i = state.cachedViews.indexOf(view.name)
		if (i > -1) state.cachedViews.splice(i, 1)
		persist(state)
	},
	DEL_OTHERS_VISITED_VIEWS: (state, view) => {
		state.visitedViews = state.visitedViews.filter(
			(v) => (v.meta && v.meta.affix) || v.path === view.path
		)
		persist(state)
	},
	DEL_OTHERS_CACHED_VIEWS: (state, view) => {
		const i = state.cachedViews.indexOf(view.name)
		state.cachedViews = i > -1 ? state.cachedViews.slice(i, i + 1) : []
		persist(state)
	},
	DEL_ALL_VISITED_VIEWS: (state) => {
		state.visitedViews = state.visitedViews.filter((v) => v.meta && v.meta.affix)
		persist(state)
	},
	DEL_ALL_CACHED_VIEWS: (state) => {
		state.cachedViews = []
		persist(state)
	},
	UPDATE_VISITED_VIEW: (state, view) => {
		const tag = toTag(view)
		const i = state.visitedViews.findIndex((v) => v.path === tag.path)
		if (i > -1) state.visitedViews.splice(i, 1, { ...state.visitedViews[i], ...tag })
		persist(state)
	},
	RESET_ALL_VIEWS: (state) => {
		state.visitedViews = []
		state.cachedViews = []
		sessionStorage.removeItem(SK_VISITED)
		sessionStorage.removeItem(SK_CACHED)
	},
}

const actions = {
	addView({ dispatch }, view) {
		dispatch('addVisitedView', view)
		dispatch('addCachedView', view)
	},
	addVisitedView({ commit }, view) {
		commit('ADD_VISITED_VIEW', view)
	},
	addCachedView({ commit }, view) {
		commit('ADD_CACHED_VIEW', view)
	},
	delView({ dispatch, state }, view) {
		return new Promise((resolve) => {
			dispatch('delVisitedView', view)
			dispatch('delCachedView', view)
			resolve({ visitedViews: [...state.visitedViews], cachedViews: [...state.cachedViews] })
		})
	},
	delVisitedView({ commit, state }, view) {
		return new Promise((resolve) => {
			commit('DEL_VISITED_VIEW', view)
			resolve([...state.visitedViews])
		})
	},
	delCachedView({ commit, state }, view) {
		return new Promise((resolve) => {
			commit('DEL_CACHED_VIEW', view)
			resolve([...state.cachedViews])
		})
	},
	delOthersViews({ dispatch, state }, view) {
		return new Promise((resolve) => {
			dispatch('delOthersVisitedViews', view)
			dispatch('delOthersCachedViews', view)
			resolve({ visitedViews: [...state.visitedViews], cachedViews: [...state.cachedViews] })
		})
	},
	delOthersVisitedViews({ commit, state }, view) {
		return new Promise((resolve) => {
			commit('DEL_OTHERS_VISITED_VIEWS', view)
			resolve([...state.visitedViews])
		})
	},
	delOthersCachedViews({ commit, state }, view) {
		return new Promise((resolve) => {
			commit('DEL_OTHERS_CACHED_VIEWS', view)
			resolve([...state.cachedViews])
		})
	},
	delAllViews({ dispatch, state }) {
		return new Promise((resolve) => {
			dispatch('delAllVisitedViews')
			dispatch('delAllCachedViews')
			resolve({ visitedViews: [...state.visitedViews], cachedViews: [...state.cachedViews] })
		})
	},
	delAllVisitedViews({ commit, state }) {
		return new Promise((resolve) => {
			commit('DEL_ALL_VISITED_VIEWS')
			resolve([...state.visitedViews])
		})
	},
	delAllCachedViews({ commit, state }) {
		return new Promise((resolve) => {
			commit('DEL_ALL_CACHED_VIEWS')
			resolve([...state.cachedViews])
		})
	},
	updateVisitedView({ commit }, view) {
		commit('UPDATE_VISITED_VIEW', view)
	},
	resetAllViews({ commit }) {
		commit('RESET_ALL_VIEWS')
	},
}

export default {
	namespaced: true,
	state,
	mutations,
	actions,
}
