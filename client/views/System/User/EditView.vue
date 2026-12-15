<template>
	<div class="dialogBox">
		<el-dialog style="margin-top: -100px" :title="prop_data.title" :visible.sync="visable" width="630px" center
			@open="handleOpenOptimized">
			<el-form ref="form" class="user-edit-form" :inline="true" :model="data" :rules="formRules"
				label-width="120px">
				<el-form-item label="账号:" prop="account">
					<el-input v-model="data.account" :disabled="prop_data.edit" style="width: 430px"></el-input>
				</el-form-item>

				<el-form-item label="密码:" prop="password">
					<el-input v-model="data.password" :show-password="prop_data.add || passwordEdited"
						style="width: 430px" @input="onPasswordInput"></el-input>
				</el-form-item>

				
				<el-form-item label="所属商户" prop="merchant_id" v-if="!IsMerchant()">
					<el-select
						v-model="data.merchant_id"
						style="width: 430px"
						clearable
						@change="onMerchantChange"
						:disabled="false"
					>
						<el-option :key="1" label="总控后台" :value="1" />
						<el-option
							v-for="item in merchantSelectOptions"
							:key="item.key"
							:label="item.value"
							:value="Number(item.key)"
						/>
					</el-select>
				</el-form-item>

				<el-form-item label="角色:" prop="role_name_pick">
					<el-cascader
						ref="cas"
						v-model="data.role_name_pick"
						:options="roles"
						:show-all-levels="false"
						clearable
						:props="{ checkStrictly: true }"
						style="width: 430px"
						@change="handleChange"
					></el-cascader>
				</el-form-item>

				<el-form-item label="状态" prop="state">
					<el-select v-model="data.state" style="width: 430px">
						<el-option v-for="item in options.state_disableenable" :key="item.key" :label="item.value"
							:value="Number(item.key)" />
					</el-select>
				</el-form-item>

				<el-form-item label="备注:">
					<el-input type="textarea" v-model="data.memo" :rows="4"
						style="width: 430px; margin-top: 2px;"></el-input>
				</el-form-item>
			</el-form>

			<span slot="footer" class="dialog-footer">
				<el-button type="primary" @click="handleCommit">
					确定
				</el-button>
			</span>
		</el-dialog>

		<google-auth-secret-dialog :show.sync="googleAuthVisible" :qr-code="googleAuthData.qr_code"
			:secret="googleAuthData.secret" />
	</div>
</template>

<script>
import dlgbase from '@/script/dlgbase'
import GoogleAuthSecretDialog from '@/components/GoogleAuthSecretDialog.vue'
import { mapGetters } from 'vuex'

export default {
	extends: dlgbase,
	components: {
		GoogleAuthSecretDialog,
	},

	data() {
		return {
			googleAuthVisible: false,
			googleAuthData: {
				qr_code: '',
				secret: '',
			},
			dlgroles: [],
			roles: [],
			roleList: [],
			passwordEdited: false,
			fakePassword: '******',
			data: {
				merchant_id: null,
				account: '',
				password: '',
				role_name: '',
				role_id: '',
				state: 1,
				memo: '',
				role_name_pick: [],
			},
			// 新增以下，为返选角色做记忆
			_pendingRoleSelection: null,
		}
	},

	computed: {
		...mapGetters(['options', 'userinfo']),

		myRoleName() {
			const u = this.userinfo || {}
			return u.role_name || u.RoleName || u.role || ''
		},

		// 总控后台已单独写死选项，这里排除 key=1，避免与 v-for 混用 v-if。
		merchantSelectOptions() {
			const list = (this.options && this.options.merchants) || []
			return list.filter((item) => `${item.key}` !== '1')
		},

		formRules() {
			return {
				account: [
					{
						required: true,
						message: '请输入账号',
						trigger: 'blur',
					},
				],
				merchant_id: [
					{
						required: true,
						message: '请选择商户',
						trigger: 'blur',
					},
				],
				role_name_pick: [
					{
						type: 'array',
						required: true,
						min: 1,
						message: '请选择角色',
						trigger: 'change',
					},
				],
			}
		},
	},

	methods: {
		/**
		 * 处理所属商户选择变化
		 */
		onMerchantChange(val) {
			this.data.role_name_pick = [];
			if (val) {
				// 只有编辑的时候才需要记录返选，下发给 getRoles -- 新增的时候保持原有逻辑不变
				if (this.prop_data.edit && this.data.role_name) {
					this._pendingRoleSelection = this.data.role_name;
				}
				this.getRoles(val);
				this.data.role_name = '';
				this.data.role_id = '';
				this.data.role_name_pick = [];
			}
		},

		/**
		 * 角色选择
		 * 选中的角色也需要赋值role_id
		 */
		handleChange(value) {
			this.data.role_name =
				value && value.length
					? value[value.length - 1]
					: ''
			if (value && value.length > 0) {
				const selectedRoleName = value[value.length - 1]
				if (!this.isRoleAssignable(selectedRoleName)) {
					this.$message.warning('只能选择下级角色')
					this.data.role_name = ''
					this.data.role_id = ''
					this.data.role_name_pick = []
					return
				}
				const selectedRole = this.roleList.find(
					(item) => item.role_name === selectedRoleName
				)
				this.data.role_id = selectedRole
					? selectedRole.role_id
					: ''
			} else {
				this.data.role_id = ''
			}
			this.$nextTick(() => {
				this.$refs.form?.validateField('role_name_pick')
				document.activeElement?.blur()
				this.$refs.cas?.toggleDropDownVisible(false)
			})
		},

		// 本商户账号只能挂下级角色；跨商户（总后台）可选该商户下角色。
		isRoleAssignable(roleName) {
			const myMerchantId = Number(
				(this.userinfo && this.userinfo.merchant_id) || 0
			)
			const selectedMerchantId = this.IsMerchant()
				? myMerchantId
				: Number(this.data.merchant_id || 0)
			if (selectedMerchantId !== myMerchantId) {
				return !!roleName
			}
			return this.canAssignRole(roleName)
		},

		// 只在编辑模式下，每次弹窗都强制拉取角色并做返选。新增时保持原有逻辑。
		handleOpenOptimized() {
			let currentMerchantId = null;
			if (this.IsMerchant()) {
				this.data.role_name_pick = [];
				currentMerchantId = this.userinfo.merchant_id;
			} else {
				currentMerchantId = this.prop_data.item && this.prop_data.item.merchant_id
					? this.prop_data.item.merchant_id
					: this.data.merchant_id;
			}

			Object.assign(
				this.data,
				this.init_data,
				this.prop_data.item
			)

			this.passwordEdited = false
			if (this.prop_data.edit) {
				this.data.password = this.fakePassword
			} else {
				this.data.password = ''
				this.data.role_name = ''
				this.data.role_id = ''
				this.data.role_name_pick = []
			}

			// ================= 角色返选优化 begin =================
			if (this.prop_data.edit) {
				// 只有编辑的时候，每次弹窗都拉角色，并处理返选
				let willSelectRoleName = null;
				if (this.data.role_name) {
					this._pendingRoleSelection = this.data.role_name;
					willSelectRoleName = this.data.role_name;
				}

				if (currentMerchantId) {
					this.getRoles(currentMerchantId, () => {
						let shouldSelect = this._pendingRoleSelection || willSelectRoleName;
						if (shouldSelect && Array.isArray(this.roles) && this.roles.length > 0) {
							const pathArr = this.findPath(this.roles, shouldSelect)
							if (pathArr && pathArr.length) {
								this.data.role_name_pick = pathArr;
								this._pendingRoleSelection = null;
							}
						}
					});
				} else {
					this.roles = [];
					this.roleList = [];
					this.data.role_name_pick = [];
				}
			} else {
				// 新增时：保持原有逻辑
				if (currentMerchantId) {
					this.getRoles(currentMerchantId);
				} else {
					this.roles = [];
					this.roleList = [];
					this.data.role_name_pick = [];
				}
			}

			if (!this.prop_data.edit) {
				this.data.role_name_pick = [];
			}
			// ================= 角色返选优化 end =================

			this.$nextTick(() => {
				this.$refs.form?.clearValidate()
			})
		},

		onPasswordInput(value) {
			if (this.prop_data.edit) {
				this.passwordEdited =
					value.length > 0 &&
					value !== this.fakePassword
			}
		},

		// 新增callback，在拉取角色完成后可以继续返选
		getRoles(merchant_id, callback) {
			setTimeout(() => {
				const param = (typeof merchant_id !== 'undefined' && merchant_id !== null)
					? { merchant_id }
					: {};
				this.$post(
					'/v1/AdminRoleOptions',
					param,
					{ noloading: true }
				).then((roledata) => {
					this.roleList = roledata.data || []
					const fullTree = this.buildTree(this.roleList)
					// 本商户只能选下级角色；总后台选其他商户时用该商户角色树。
					const myMerchantId = Number(
						(this.userinfo && this.userinfo.merchant_id) || 0
					)
					const selectedMerchantId =
						merchant_id != null && merchant_id !== ''
							? Number(merchant_id)
							: myMerchantId
					if (
						selectedMerchantId === myMerchantId &&
						this.myRoleName
					) {
						this.roles = this.filterDescendantRoles(
							fullTree,
							this.myRoleName
						)
					} else {
						this.roles = fullTree
					}
					if (
						this.prop_data.add &&
						!this.roles.length
					) {
						this.$message.warning('请新增角色')
					}
					// 只有编辑时，才去做角色返选
					let toSelectRole = (this.prop_data.edit && this._pendingRoleSelection) || (this.prop_data.edit && this.data.role_name)
					if (toSelectRole && Array.isArray(this.roles) && this.roles.length > 0) {
						const pathArr = this.findPath(this.roles, toSelectRole)
						if (pathArr && pathArr.length) {
							this.data.role_name_pick = pathArr
						}
						this._pendingRoleSelection = null; // 返选过后清空
					}
					if (typeof callback === 'function') {
						callback();
					}
				})
			}, 100)
		},

		isDescendantOf(roleName, ancestorRoleName) {
			if (!roleName || !ancestorRoleName) {
				return false
			}
			if (`${roleName}` === `${ancestorRoleName}`) {
				return false
			}
			const parentMap = {}
			this.roleList.forEach(item => {
				parentMap[item.role_name] = item.parent || ''
			})
			let current = roleName
			while (current) {
				const parent = parentMap[current]
				if (!parent) {
					return false
				}
				if (`${parent}` === `${ancestorRoleName}`) {
					return true
				}
				current = parent
			}
			return false
		},
		canAssignRole(roleName) {
			const myRole = this.myRoleName
			if (!myRole || !roleName) {
				return false
			}
			if (`${roleName}` === `${myRole}`) {
				return false
			}
			return this.isDescendantOf(
				roleName,
				myRole
			)
		},

		findRoleNode(tree, roleName) {
			for (const node of tree || []) {
				if (`${node.value}` === `${roleName}`) {
					return node
				}
				const found = this.findRoleNode(
					node.children,
					roleName
				)
				if (found) {
					return found
				}
			}
			return null
		},

		filterDescendantRoles(tree, roleName) {
			const node = this.findRoleNode(
				tree,
				roleName
			)
			return node && node.children
				? node.children
				: []
		},

		commitData(next) {
			if (this.prop_data.edit) {
				this.$refs.form.validate((valid) => {
					if (!valid) {
						return
					}
					if (
						this.data.role_name_pick.length > 0
					) {
						this.data.role_name =
							this.data.role_name_pick[
								this.data.role_name_pick.length - 1
							]
						const selectedRoleName = this.data.role_name
						if (!this.isRoleAssignable(selectedRoleName)) {
							this.$message.warning('只能选择下级角色')
							return
						}
						const selectedRole = this.roleList.find(
							(item) => item.role_name === selectedRoleName
						)
						this.data.role_id = selectedRole
							? selectedRole.role_id
							: ''
					} else {
						this.data.role_id = ''
					}
					const data = {
						id: this.data.id,
						role_name: this.data.role_name,
						role_id: this.data.role_id,
						state: this.data.state,
						memo: this.data.memo,
						merchant_id: this.IsMerchant() ? this.userinfo.merchant_id : this.data.merchant_id
					}
					if (
						this.passwordEdited &&
						this.data.password
					) {
						data.password = this.data.password
					}
					this.$post(
						'/v1/AdminUserUpdate',
						data
					).then(() => {
						this.$message.success('修改成功')
						next(true)
					})
					return
				})

			}

			if (!this.prop_data.add) {
				return
			}

			if (!this.$refs.form) {
				return
			}

			this.$refs.form.validate((valid) => {
				if (!valid) {
					return
				}

				if (
					this.data.role_name_pick.length > 0
				) {
					this.data.role_name =
						this.data.role_name_pick[
						this.data.role_name_pick.length - 1
						]
					const selectedRoleName = this.data.role_name
					if (!this.isRoleAssignable(selectedRoleName)) {
						this.$message.warning('只能选择下级角色')
						return
					}
					const selectedRole = this.roleList.find(
						(item) => item.role_name === selectedRoleName
					)
					this.data.role_id = selectedRole
						? selectedRole.role_id
						: ''
				} else {
					this.data.role_id = ''
				}

				const data = JSON.parse(
					JSON.stringify(this.data)
				)

				if (!data.password) {
					delete data.password
				}

				delete data.role_name_pick

				this.$post(
					'/v1/AdminUserCreate',
					{
						...data,
						merchant_id: this.IsMerchant() ? this.userinfo.merchant_id : this.data.merchant_id
					}
				).then((res) => {
					this.$message.success('添加成功')
					next(true)
					if (
						res &&
						(res.qr_code || res.secret)
					) {
						this.googleAuthData = {
							qr_code: res.qr_code || '',
							secret: res.secret || '',
						}
						this.$nextTick(() => {
							this.googleAuthVisible = true
						})
					}
				})
			})
		},

		buildTree(list) {
			const map = {}
			const tree = []
			list.forEach(item => {
				map[item.role_name] = {
					value: item.role_name,
					label: item.role_name,
				}
			})
			list.forEach(item => {
				const node = map[item.role_name]
				if (!item.parent) {
					tree.push(node)
					return
				}
				const parentNode = map[item.parent]
				if (parentNode) {
					if (!parentNode.children) {
						parentNode.children = []
					}
					parentNode.children.push(node)
				} else {
					tree.push(node)
				}
			})
			return tree
		},

		findPath(tree, target) {
			function dfs(node) {
				if (!node) {
					return []
				}
				if (node.value === target) {
					return [node.value]
				}
				for (const child of node.children || []) {
					const res = dfs(child)
					if (res.length) {
						return [node.value, ...res]
					}
				}
				return []
			}
			for (const root of tree) {
				const res = dfs(root)
				if (res.length) {
					return res
				}
			}
			return []
		},
	},
}
</script>

<style scoped>
.user-edit-form ::v-deep .el-form-item {
	margin-bottom: 10px;
	margin-right: 0;
}
</style>