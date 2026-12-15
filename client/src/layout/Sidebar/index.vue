<template>
	<div class="has-logo">
		<logo v-if="true" :collapse="isCollapse" />
		<el-scrollbar wrap-class="scrollbar-wrapper">
			<el-menu :default-active="activeMenu" :collapse="isCollapse" :background-color="variables.menuBg"
				:text-color="variables.menuText" :unique-opened="false" :active-text-color="variables.menuActiveText"
				:collapse-transition="false" mode="vertical">
				<sidebar-item v-for="route in routes" :key="route.path" :item="route" :base-path="route.path" />
			</el-menu>
		</el-scrollbar>
	</div>
</template>

<script>
import { mapGetters } from 'vuex'
import Logo from './Logo'
import SidebarItem from './SidebarItem'
import variables from '@/styles/variables.scss'
import { getRouters } from '@/script/router'
import { buildMenusFromAuth } from '@/script/permission'
export default {
	data() {
		return {
			routes: [],
		}
	},
	components: { SidebarItem, Logo },
	computed: {
		...mapGetters(['userinfo']),
		...mapGetters(['sidebar']),
		...mapGetters(['origin_auth']),
		activeMenu() {
			const route = this.$route
			const { meta, path } = route
			if (meta.activeMenu) {
				return meta.activeMenu
			}
			return path
		},
		variables() {
			return variables
		},
		isCollapse() {
			return !this.sidebar.opened
		},
	},
	watch: {
		origin_auth() {
			this.buildRoutes()
		},
	},
	mounted() {
		this.buildRoutes()
	},
	methods: {
		buildRoutes() {
			this.routes = buildMenusFromAuth(getRouters(), this.origin_auth)
		},
	},
}
</script>
