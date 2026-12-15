<template>
	<div class="table_container" ref="table_container">
		<div class="table_header" ref="table_header">
			<el-form :inline="true" :model="filters">

				<el-form-item v-if="!IsMerchant()">
					<el-select v-model="filters.merchant_ids" multiple filterable clearable collapse-tags
						reserve-keyword default-first-option class="filter-merchant-select" placeholder="请选择商户">

						<el-option v-for="item in merchantsOptions" :key="item.id" :label="String(item.name)"
							:value="Number(item.id)" />

					</el-select>
				</el-form-item>

				<el-form-item>
					<el-button type="primary" icon="el-icon-search" v-on:click="handleQuery">
						查询
					</el-button>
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
				ref="roleTable"
				row-class-name="no-tree-arrow"
				:show-summary="false"
				:default-expand-all="false"
			>

				<el-table-column
					align="left"
					prop="role_name"
					label="角色名"
					width="200"
				>
					<template #default="scope">
						<div
							class="role-name-cell"
							:style="{
								display: 'flex',
								alignItems: 'center',
								paddingLeft: 12 * getNodeLevel(scope.row) + 'px'
							}"
						>
							<!-- 父级（层级为0）加粗，子级字体大小不变 -->
							<span :style="getNodeLevel(scope.row) === 0 ? 'font-weight: bold;' : ''">{{ scope.row.role_name }}</span>
							<template v-if="hasChildren(scope.row)">
								<i
									:class="isRowExpanded(scope.row) ? 'el-icon-arrow-down' : 'el-icon-arrow-right'"
									class="toggle-arrow"
									style="margin-left:8px;cursor:pointer;transition: transform .2s;"
									@click.stop="toggleRowExpand(scope.row)"
								></i>
							</template>
						</div>
					</template>
				</el-table-column>

				<el-table-column align="center" prop="merchant_id" label="商户名" width="160" v-if="!IsMerchant()">
					<template slot-scope="scope">
						<span>
							{{ scope.row.merchant_id === 1 ? '总控后台' : getMerchantName(scope.row.merchant_id) }}
						</span>
					</template>
				</el-table-column>
				<el-table-column align="center" prop="memo" label="备注" width="160"/>
				<el-table-column align="center" prop="create_time" label="创建时间" width="160">
					<template slot-scope="scope">
						<span>
							{{ TimeFormat(scope.row.create_time) }}
						</span>
					</template>
				</el-table-column>

				<el-table-column label="操作" min-width="300">
					<template slot-scope="scope">
						<el-button
							type="text"
							icon="el-icon-plus"
							size="mini"
							class="green"
							@click.native="handleAdd(0, scope.row)"
							v-show="canAddChildRole(scope.row)"
						>
							添加子角色
						</el-button>

						<el-button
							type="text"
							icon="el-icon-edit"
							size="mini"
							class="blue"
							@click.native="openRoleAuth(scope.row, 0)"
						>
							编辑权限
						</el-button>

						<el-button
							type="text"
							icon="el-icon-delete"
							size="mini"
							class="red"
							@click.native="handleDelete(scope.row)"
							v-show="scope.row.parent !== ''"
						>
							删除角色
						</el-button>
					</template>
				</el-table-column>
			</el-table>
		</div>

		<div class="table_footer" ref="table_footer" v-show="pagination">
			<div>
				<edit-view :show.sync="dialog0.show" :prop_data="dialog0" @getTableData="getTableData" />
			</div>
		</div>
	</div>
</template>

<script>

import '@/styles/main.css'
import base from '@/script/base'
import EditView from './EditView.vue'
import { mapGetters } from 'vuex'

export default {

	extends: base,

	components: {
		EditView
	},

	data() {
		return {
			filters: {
				merchant_ids: [],
			},
			roleList: [],
			merchantsOptions: [],
			expandedRowKeys: [],
			// 新增缓存id->parent_id映射用于查找层级
			roleParentMap: {},
		}
	},

	computed: {
		...mapGetters([
			'userinfo',
			'options'
		]),

		myRoleName() {
			const u = this.userinfo || {}
			return (
				u.role_name ||
				u.RoleName ||
				u.role ||
				''
			)
		},
	},

	created() {
		this.getTableData()
	},

	mounted() {
		const options = this.mapMerchantOptions(this.options.merchants)
		options.unshift({ key: 1, value: '总控后台', id: 1, name: '总控后台' })
		this.merchantsOptions = options
		this.expandedRowKeys = [];
		this.$nextTick(() => {
			this.setExpandRowSameHeight();
		});
	},

	methods: {
		getRowKey(row) {
			return String(row.id)
		},

		// 新增: 获取某行在树中的层级（根为0，子为1，孙为2....）
		getNodeLevel(row) {
			let id = row.id
			let parent = this.roleParentMap[id]
			let level = 0
			while (
				parent !== undefined &&
				parent !== null &&
				parent !== "" &&
				parent !== 0 &&
				parent !== "0"
			) {
				level++
				parent = this.roleParentMap[parent]
			}
			return level
		},

		hasChildren(row) {
			return Array.isArray(row.children) && row.children.length > 0;
		},
		isRowExpanded(row) {
			return this.expandedRowKeys.includes(row.id)
		},
		toggleRowExpand(row) {
			const table = this.$refs.roleTable;
			const key = row.id;
			const idx = this.expandedRowKeys.indexOf(key);
			if (idx > -1) {
				this.expandedRowKeys.splice(idx, 1);
				if (table && table.toggleRowExpansion) {
					table.toggleRowExpansion(row, false);
				} else if(table && table.store) {
					table.store.toggleRowExpansion(row, false);
				}
			} else {
				this.expandedRowKeys.push(key);
				if (table && table.toggleRowExpansion) {
					table.toggleRowExpansion(row, true);
				} else if(table && table.store) {
					table.store.toggleRowExpansion(row, true);
				}
			}
			this.$nextTick(() => {
				this.setExpandRowSameHeight();
			});
		},

		setExpandRowSameHeight() {
			// 让所有展开行高度和普通行一样
			const table = this.$refs.roleTable;
			if (!table || !table.$el) return;
			const rows = table.$el.querySelectorAll('.el-table__body tr');
			const normalRow = Array.prototype.find.call(rows, tr => !tr.classList.contains('el-table__row--expanded'));
			if (!normalRow) return;
			const normalRowHeight = normalRow.offsetHeight;
			const expandRows = table.$el.querySelectorAll('.el-table__row--expanded');
			expandRows.forEach(tr => {
				tr.style.height = normalRowHeight + 'px';
				const td = tr.querySelector('td');
				if (td) {
					td.style.height = normalRowHeight + 'px';
					td.style.padding = "0";
					td.style.verticalAlign = "middle";
				}
			});
		},

		getTableData(next) {
			let data = this.getQueryData()
			delete data.page
			delete data.page_size
			this.$post(
				'/v1/AdminRoleList',
				data
			).then((result) => {
				this.roleList = result.data || []
				// 新增：构建id到parent_id的map
				this.roleParentMap = {};
				for (let i = 0; i < this.roleList.length; i++) {
					let r = this.roleList[i]
					if (r && r.id !== undefined) {
						this.roleParentMap[r.id] = r.parent_id
					}
				}
				this.table_data = this.buildTree(this.roleList)
				this.$nextTick(() => {
					this.expandedRowKeys = [];
					if (this.$refs.table_middle) {
						this.table_hight = this.$refs.table_middle.offsetHeight
					}
					this.setExpandRowSameHeight();
				})
				if (next) {
					next()
				}
			})
		},

		getRoleParent(roleName) {
			const item = this.roleList.find((r) => `${r.role_name}` === `${roleName}`)
			return item ? (item.parent || '') : ''
		},

		isSiblingRole(row) {
			const myRole = this.myRoleName
			if (!myRole || !row || !row.role_name) {
				return false
			}
			if (`${row.role_name}` === `${myRole}`) {
				return false
			}
			const myParent = this.getRoleParent(myRole)
			return (!!myParent && `${row.parent}` === `${myParent}`)
		},

		isDescendantOf(roleName, ancestorRoleName) {
			if (!roleName || !ancestorRoleName) {
				return false
			}
			if (`${roleName}` === `${ancestorRoleName}`) {
				return false
			}
			const parentMap = {}
			this.roleList.forEach((item) => {
				parentMap[item.role_name] = item.parent || ''
			})
			let current = roleName
			while (current) {
				const parent = parentMap[current]
				if (!parent) {
					return false
				}
				if (parent === ancestorRoleName) {
					return true
				}
				current = parent
			}
			return false
		},

		// 只能给自己的角色挂直接子角色，孙子及以下不展示添加入口。
		canAddChildRole(row) {
			return this.isSelfRole(row) && this.canPageAdd
		},

		canEditRole(row) {
			const myRole = this.myRoleName
			if (!myRole || !row || !row.role_name) {
				return false
			}
			if (`${row.role_name}` === `${myRole}`) {
				return false
			}
			if (this.isSiblingRole(row)) {
				return false
			}
			return this.isDescendantOf(row.role_name, myRole)
		},

		canViewRole(row) {
			const myRole = this.myRoleName
			if (!myRole || !row || !row.role_name) {
				return false
			}
			if (`${row.role_name}` === `${myRole}`) {
				return true
			}
			if (this.isSiblingRole(row)) {
				return false
			}
			if (this.isDescendantOf(myRole, row.role_name)) {
				return false
			}
			return this.isDescendantOf(row.role_name, myRole)
		},

		canDeleteRole(row) {
			const myRole = this.myRoleName
			if (!myRole || !row || !row.role_name) {
				return false
			}
			if (`${row.role_name}` === `${myRole}`) {
				return true
			}
			if (this.isSiblingRole(row)) {
				return false
			}
			if (this.isDescendantOf(myRole, row.role_name)) {
				return false
			}
			return this.isDescendantOf(row.role_name, myRole)
		},

		isSelfRole(row) {
			const myRole = this.myRoleName
			if (!myRole || !row || !row.role_name) {
				return false
			}
			return (`${row.role_name}` === `${myRole}`)
		},

		canOpenRoleAuth(row) {
			if (!this.canViewRole(row)) {
				return false
			}
			if (this.canEditRole(row)) {
				return (this.canPageEdit || this.canPageView)
			}
			if (this.isSelfRole(row)) {
				return (this.canPageView || this.canPageEdit)
			}
			return false
		},

		openRoleAuth(row, index) {
			const item = this.roleList.find(r => `${r.id}` === `${row.id}`);

			let parentItem = null;
			if (item && item.parent_id && `${item.parent_id}` !== '0') {
				parentItem = this.roleList.find(r => `${r.id}` === `${item.parent_id}`) || null;
			}
			if(item.parent_id ==0) {
				parentItem = row;
			}
			this.dialog0.parent =parentItem;
			this.handleEdit(item || row, index);
		},

		AddItem(index, next, item) {
			if (index == 0) {
				this.$set(this.dialog0, 'readonly', false)
				next('添加角色')
			}
		},

		ModifyItem(index, next, item) {
			if (index == 0) {
				const readonly = false
				this.$set(this.dialog0, 'readonly', readonly)
				next('编辑角色')
			}
		},

		DeleteItem(item) {
			this.$post(
				'/v1/AdminRoleDelete',
				{
					id: item.id
				},
				{
					google: true
				}
			).then(() => {
				this.$message.success('删除成功')
				this.getTableData()
			})
		},

		buildTree(list) {
			const sourceList = Array.isArray(list) ? list : []
			const nodeMap = new Map()
			sourceList.forEach((item) => {
				if (item === null || item === undefined) {
					return
				}
				const node = {
					...item
				}
				node.children = []
				nodeMap.set(String(item.id), node)
			})

			const roots = []

			const isRootParentId = (parentId) => {
				return (
					parentId === null ||
					parentId === undefined ||
					parentId === '' ||
					parentId === 0 ||
					`${parentId}` === '0'
				)
			}

			sourceList.forEach((item) => {
				if (item === null || item === undefined) {
					return
				}

				const node = nodeMap.get(String(item.id))
				if (!node) {
					return
				}

				const parentId = item.parent_id

				if (isRootParentId(parentId)) {
					roots.push(node)
					return
				}

				const parentNode = nodeMap.get(String(parentId))
				if (parentNode) {
					parentNode.children.push(node)
				} else {
					roots.push(node)
				}
			})

			const cleanTree = (node) => {
				if (!node.children || node.children.length === 0) {
					delete node.children
					return
				}
				node.children.forEach(cleanTree)
			}
			roots.forEach(cleanTree)
			return roots
		}
	},

}
</script>

<style>
.el-dropdown-link {
	cursor: pointer;
	color: #409eff;
}

.el-icon-arrow-down, .el-icon-arrow-right {
	font-size: 14px;
}

.role-name-cell .toggle-arrow {
	font-size: 14px;
	margin-left: 8px;
	vertical-align: middle;
}

.role-name-cell {
	display: flex;
	align-items: center;
}

/* 保持隐藏树展开箭头 */
.no-tree-arrow .el-table__expand-icon,
.no-tree-arrow .el-table__expand-icon--expanded
{
	display: none !important;
}

/* 去掉 el-table__indent 的 padding-left，避免撑开表格单元格 */
.el-table__indent {
	padding-left: 0 !important;
}

/* 隐藏 el-table__placeholder，避免撑开td高度 */
.el-table__placeholder {
	display: none !important;
	height: 0 !important;
	padding: 0 !important;
	min-height: 0 !important;
}
</style>