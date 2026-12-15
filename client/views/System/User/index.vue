<template>
	<div class="table_container" ref="table_container">
		<div class="table_header" ref="table_header">
			<el-form :inline="true" :model="filters">
				<el-form-item label="">
					<el-input v-model="filters.account" placeholder="账号" style="width: 150px" clearable></el-input>
				</el-form-item>
				<el-form-item v-if="!IsMerchant()">
					<el-select
						v-model="filters.merchant_ids"
						multiple
						filterable
						clearable
						collapse-tags
						reserve-keyword
						default-first-option
						class="filter-merchant-select"
						placeholder="请选择商户"
					>
						<el-option
							v-for="item in merchantsOptions"
							:key="item.id"
							:label="String(item.name)"
							:value="Number(item.id)"
						/>
					</el-select>
				</el-form-item>
				<el-form-item>
					<el-button type="primary" icon="el-icon-search" v-on:click="handleQuery" class="search">查询</el-button>
					<el-button
						v-if="canPageAdd"
						type="primary"
						icon="el-icon-plus"
						class="mr10 search"
						@click="handleAdd(0)"
					>添加</el-button>
				</el-form-item>
			</el-form>
		</div>
		<div class="table_middle" ref="table_middle">
			<el-table
				:data="table_data"
				border
				class="table"
				:max-height="table_hight"
				:highlight-current-row="true"
				:row-key="getRowKey"
				:tree-props="{ children: 'children', hasChildren: 'hasChildren' }"
				:expand-row-keys="expandedRowKeys"
				ref="userTable"
				row-class-name="no-tree-arrow"
				:default-expand-all="false"
			>
				<el-table-column align="left" prop="account" label="账号" min-width="180">
					<template #default="scope">
						<div
							class="user-name-cell"
							:style="{
								display: 'flex',
								alignItems: 'center',
								paddingLeft: 12 * getNodeLevel(scope.row) + 'px'
							}"
						>
							<span :style="getNodeLevel(scope.row) === 0 ? 'font-weight: bold;' : ''">
								{{ scope.row.account }}
							</span>
							<template v-if="hasChildren(scope.row)">
								<i
									:class="isRowExpanded(scope.row) ? 'el-icon-arrow-down' : 'el-icon-arrow-right'"
									class="toggle-arrow"
									style="margin-left:8px;cursor:pointer;"
									@click.stop="toggleRowExpand(scope.row)"
								></i>
							</template>
						</div>
					</template>
				</el-table-column>
				<el-table-column
					align="center"
					prop="merchant_id"
					label="所属商户"
					v-if="!IsMerchant()"
					width="100"
				>
					<template slot-scope="scope">
						<span>
							{{ scope.row.merchant_id === 1 ? '总控后台' : getMerchantNames(scope.row.merchant_id) }}
						</span>
					</template>
				</el-table-column>
				<el-table-column align="center" prop="role_name" label="角色" width="120"></el-table-column>
				<el-table-column align="center" label="状态" width="100">
					<template slot-scope="scope">
						<span :class="StateClass(scope.row.state)">
							{{ StateDisableEnable(scope.row.state) }}
						</span>
					</template>
				</el-table-column>
				<el-table-column align="center" prop="create_time" label="创建时间" width="160">
					<template slot-scope="scope">
						<span>{{ TimeFormat(scope.row.create_time) }}</span>
					</template>
				</el-table-column>
				<el-table-column align="center" prop="login_time" label="登录时间" width="160">
					<template slot-scope="scope">
						<span>{{ TimeFormat(scope.row.login_time) }}</span>
					</template>
				</el-table-column>
				<el-table-column align="center" prop="login_ip" label="登录ip" width="120"></el-table-column>
				<el-table-column align="center" prop="login_count" label="登录次数" width="80"></el-table-column>
				<el-table-column align="center" prop="memo" label="备注" width="200"></el-table-column>
				<el-table-column label="操作" align="left" min-width="100">
					<template slot-scope="scope">
						<el-dropdown trigger="click" v-if="canShowUserActions">
							<span class="el-dropdown-link">操作<i class="el-icon-arrow-down el-icon--right"></i></span>
							<el-dropdown-menu slot="dropdown">
								<el-dropdown-item
									v-if="canPageEdit"
									@click.native="handleEdit(scope.row, 0)"
								>编辑</el-dropdown-item>
								<el-dropdown-item
									v-if="canPageChangeVerify"
									@click.native="handleEdit(scope.row, 1)"
								>重置谷歌秘钥</el-dropdown-item>
								<el-dropdown-item
									v-if="canPageDelete"
									@click.native="handleDelete(scope.row)"
									class="red"
								>删除账号</el-dropdown-item>
							</el-dropdown-menu>
						</el-dropdown>
					</template>
				</el-table-column>
			</el-table>
		</div>
		<div class="table_footer" ref="table_footer">
			<div>
				<google-auth-secret-dialog
					:show.sync="googleAuthVisible"
					:qr-code="googleAuthData.qr_code"
					:secret="googleAuthData.secret"
				/>
			</div>
			<div>
				<edit-view :show.sync="dialog0.show" :prop_data="dialog0" @getTableData="getTableData" />
			</div>
		</div>
	</div>
</template>
<script>
/**
 * 账号列表可见范围与角色规则一致；仅展示账号，按所属角色层级挂树。
 */
import '@/styles/main.css'
import base from '@/script/base'
import GoogleAuthSecretDialog from '@/components/GoogleAuthSecretDialog.vue'
import EditView from './EditView.vue'
import { mapGetters } from 'vuex'

export default {
	extends: base,
	components: { EditView, GoogleAuthSecretDialog },
	data() {
		return {
			googleAuthVisible: false,
			googleAuthData: {
				qr_code: '',
				secret: '',
			},
			filters: {
				merchant_id: '',
				account: '',
				merchant_ids: [],
			},
			userList: [],
			table_data: [],
			merchantsOptions: [],
			expandedRowKeys: [],
			roleParentMap: {},
		}
	},
	computed: {
		...mapGetters(['options']),
		canShowUserActions() {
			return this.canPageEdit || this.canPageChangeVerify || this.canPageDelete
		},
	},
	created() {
		this.getTableData()
	},
	mounted() {
		const options = this.mapMerchantOptions(this.options.merchants)
		options.unshift({ key: 1, value: '总控后台', id: 1, name: '总控后台' })
		this.merchantsOptions = options
	},
	methods: {
		getRowKey(row) {
			return String(row.tree_id || row.id)
		},

		getNodeLevel(row) {
			let id = row.tree_id
			let parent = this.roleParentMap[id]
			let level = 0
			while (
				parent !== undefined &&
				parent !== null &&
				parent !== '' &&
				parent !== 0 &&
				parent !== '0'
			) {
				level++
				parent = this.roleParentMap[parent]
			}
			return level
		},

		hasChildren(row) {
			return Array.isArray(row.children) && row.children.length > 0
		},

		isRowExpanded(row) {
			return this.expandedRowKeys.includes(this.getRowKey(row))
		},

		toggleRowExpand(row) {
			const table = this.$refs.userTable
			const key = this.getRowKey(row)
			const idx = this.expandedRowKeys.indexOf(key)
			if (idx > -1) {
				this.expandedRowKeys.splice(idx, 1)
				if (table && table.toggleRowExpansion) {
					table.toggleRowExpansion(row, false)
				}
			} else {
				this.expandedRowKeys.push(key)
				if (table && table.toggleRowExpansion) {
					table.toggleRowExpansion(row, true)
				}
			}
		},

		getTableData() {
			let data = this.getQueryData()
			delete data.page
			delete data.page_size
			this.$post('/v1/AdminUserList', data).then((result) => {
				this.userList = result.data || []
				this.table_data = this.buildUserTree(this.userList)
				this.roleParentMap = {}
				this.collectParentMap(this.table_data, null)
				this.expandedRowKeys = []
				this.$nextTick(() => {
					if (this.$refs.table_middle) {
						this.table_hight = this.$refs.table_middle.offsetHeight
					}
				})
			})
		},

		collectParentMap(nodes, parentId) {
			;(nodes || []).forEach((node) => {
				const id = this.getRowKey(node)
				this.roleParentMap[id] = parentId
				if (node.children && node.children.length) {
					this.collectParentMap(node.children, id)
				}
			})
		},

		// 只展示账号：同角色为兄弟；下级角色账号挂到上级角色的第一个账号下。
		buildUserTree(users) {
			const list = (Array.isArray(users) ? users : [])
				.map((user) => ({
					...user,
					tree_id: String(user.id),
					children: [],
				}))
				.sort((a, b) => Number(a.id) - Number(b.id))

			const byRole = new Map()
			list.forEach((user) => {
				const roleId = Number(user.role_id || 0)
				if (!byRole.has(roleId)) {
					byRole.set(roleId, [])
				}
				byRole.get(roleId).push(user)
			})

			const anchorByRole = new Map()
			byRole.forEach((arr, roleId) => {
				if (arr.length) {
					anchorByRole.set(roleId, arr[0])
				}
			})

			const roots = []
			const childSet = new Set()
			list.forEach((user) => {
				const parentRoleId = Number(user.role_parent_id || 0)
				const parent = parentRoleId ? anchorByRole.get(parentRoleId) : null
				if (parent && String(parent.id) !== String(user.id)) {
					parent.children.push(user)
					childSet.add(String(user.id))
				}
			})
			list.forEach((user) => {
				if (!childSet.has(String(user.id))) {
					roots.push(user)
				}
			})

			const clean = (node) => {
				if (!node.children || node.children.length === 0) {
					delete node.children
					return
				}
				node.children.forEach(clean)
			}
			roots.forEach(clean)
			return roots
		},

		getMerchantNames(val) {
			const merchants = this.options.merchants || []
			if (val === undefined || val === null || val === '') return ''
			if (typeof val === 'number' || (typeof val === 'string' && val !== '')) {
				const found = merchants.find((m) => String(m.key) === String(val))
				return found ? found.value : val
			}
			return val
		},

		ModifyItem(index, next, item) {
			if (index == 0) next('编辑账号')
			if (index == 1) {
				let data = { id: item.id }
				this.$post('/v1/AdminUserChangeVerifySecretEx', data).then((result) => {
					this.googleAuthData = {
						qr_code: result.qr_code || '',
						secret: result.secret || '',
					}
					this.googleAuthVisible = true
				})
			}
		},
		AddItem(index, next) {
			if (index == 0) next('添加账号')
		},
		DeleteItem(item) {
			this.$post('/v1/AdminUserDelete', { id: item.id }).then(() => {
				this.$message.success('删除成功')
				this.getTableData()
			})
		},
	},
}
</script>

<style>
.el-dropdown-link {
	cursor: pointer;
	color: #409eff;
}

.el-icon-arrow-down,
.el-icon-arrow-right {
	font-size: 12px;
}

.user-name-cell .toggle-arrow {
	font-size: 14px;
	margin-left: 8px;
	vertical-align: middle;
}

.user-name-cell {
	display: flex;
	align-items: center;
}

.no-tree-arrow .el-table__expand-icon,
.no-tree-arrow .el-table__expand-icon--expanded {
	display: none !important;
}

.el-table__indent {
	padding-left: 0 !important;
}

.el-table__placeholder {
	display: none !important;
	height: 0 !important;
	padding: 0 !important;
	min-height: 0 !important;
}
</style>
