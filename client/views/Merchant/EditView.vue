<template>
	<div class="dialogBox">
		<el-dialog
			style="margin-top: -100px"
			:title="prop_data.title"
			:visible.sync="visable"
			width="630px"
			center
			@open="handleOpenOptimized"
		>
			<el-form ref="form" class="merchant-edit-form" :model="data" :rules="formRules" label-width="120px">
				<el-form-item label="商户名称:" prop="merchant_name">
					<el-input v-model="data.merchant_name" style="width: 430px" />
				</el-form-item>

				<template v-if="prop_data.add">
					<el-form-item label="超管账号:" prop="account">
						<el-input v-model="data.account" style="width: 430px" />
					</el-form-item>
					<el-form-item label="超管密码:" prop="password">
						<el-input v-model="data.password" show-password style="width: 430px" />
					</el-form-item>
				</template>

				<el-form-item label="状态" prop="state">
					<el-select v-model="data.state" style="width: 430px">
						<el-option
							v-for="item in options.state_disableenable"
							:key="item.key"
							:label="item.value"
							:value="Number(item.key)"
						/>
					</el-select>
				</el-form-item>

				<el-form-item label="备注:">
					<el-input type="textarea" v-model="data.memo" :rows="4" style="width: 430px" />
				</el-form-item>
			</el-form>

			<span slot="footer" class="dialog-footer">
				<el-button type="primary" @click="handleCommit">确定</el-button>
			</span>
		</el-dialog>
	</div>
</template>

<script>
import dlgbase from '@/script/dlgbase'
import { mapGetters } from 'vuex'

export default {
	extends: dlgbase,
	data() {
		return {
			data: {
				merchant_id: null,
				merchant_name: '',
				account: '',
				password: '',
				state: 1,
				memo: '',
			},
		}
	},
	computed: {
		...mapGetters(['options']),
		formRules() {
			const rules = {
				merchant_name: [{ required: true, message: '请输入商户名称', trigger: 'blur' }],
				state: [{ required: true, message: '请选择状态', trigger: 'change' }],
			}
			if (this.prop_data && this.prop_data.add) {
				rules.account = [{ required: true, message: '请输入超管账号', trigger: 'blur' }]
				rules.password = [{ required: true, message: '请输入超管密码', trigger: 'blur' }]
			}
			return rules
		},
	},
	methods: {
		handleOpenOptimized() {
			this.handleOpen()
			if (this.prop_data.add) {
				this.data = {
					merchant_id: null,
					merchant_name: '',
					account: '',
					password: '',
					state: 1,
					memo: '',
				}
				this.$nextTick(() => {
					this.$refs.form && this.$refs.form.clearValidate()
				})
				return
			}
			if (this.prop_data.edit && this.prop_data.item) {
				const item = this.prop_data.item
				this.data = {
					merchant_id: item.merchant_id,
					merchant_name: item.merchant_name || '',
					account: '',
					password: '',
					state: Number(item.state || 1),
					memo: item.memo || '',
				}
				this.$nextTick(() => {
					this.$refs.form && this.$refs.form.clearValidate()
				})
			}
		},
		commitData(next) {
			if (!this.$refs.form) return
			this.$refs.form.validate((valid) => {
				if (!valid) return

				if (this.prop_data.edit) {
					this.$post('/v1/MerchantUpdate', {
						merchant_id: this.data.merchant_id,
						merchant_name: this.data.merchant_name,
						state: this.data.state,
						memo: this.data.memo,
					}).then(() => {
						this.$message.success('修改成功')
						this.$store.dispatch('app/refreshOptions')
						next(true)
					})
					return
				}

				if (!this.prop_data.add) return

				const account = this.data.account
				const password = this.data.password
				this.$post('/v1/MerchantCreate', {
					merchant_name: this.data.merchant_name,
					account,
					password,
					state: this.data.state,
					memo: this.data.memo,
				}).then((res) => {
					this.$message.success('添加成功')
					next(true)
					this.$emit('created', {
						merchant_id: res && res.merchant_id,
						qr_code: res && res.qr_code,
						secret: res && res.secret,
						account,
						password,
					})
				})
			})
		},
	},
}
</script>

<style scoped>
.merchant-edit-form ::v-deep .el-form-item {
	margin-bottom: 18px;
	margin-right: 0;
}
</style>
