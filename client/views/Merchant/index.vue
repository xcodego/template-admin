<template>
	<div class="table_container" ref="table_container">
		<div class="table_header" ref="table_header">
			<el-form :inline="true" :model="filters">
				<el-form-item label="">
					<el-input v-model="filters.merchant_name" placeholder="商户名称" style="width: 160px" clearable />
				</el-form-item>
				<el-form-item label="">
					<el-select v-model="filters.state" style="width: 120px" clearable placeholder="状态">
						<el-option
							v-for="item in options.state_disableenable"
							:key="item.key"
							:label="item.value"
							:value="Number(item.key)"
						/>
					</el-select>
				</el-form-item>
				<el-form-item>
					<el-button type="primary" icon="el-icon-search" class="search" @click="handleQuery">查询</el-button>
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
			<el-table :data="table_data" border class="table" :max-height="table_hight" :highlight-current-row="true">
				<el-table-column align="center" prop="merchant_id" label="商户ID" width="120" />
				<el-table-column align="center" prop="merchant_name" label="商户名称" min-width="160" />
				<el-table-column align="center" label="状态" width="100">
					<template slot-scope="scope">
						<span :class="StateClass(scope.row.state)">
							{{ StateDisableEnable(scope.row.state) }}
						</span>
					</template>
				</el-table-column>
				<el-table-column align="center" prop="memo" label="备注" min-width="160" />
				<el-table-column align="center" prop="create_time" label="创建时间" width="160">
					<template slot-scope="scope">
						<span>{{ TimeFormat(scope.row.create_time) }}</span>
					</template>
				</el-table-column>
				<el-table-column label="操作" align="left" min-width="120">
					<template slot-scope="scope">
						<el-button
							v-if="canPageEdit"
							type="text"
							icon="el-icon-edit"
							size="mini"
							@click.native="handleEdit(scope.row, 0)"
						>编辑</el-button>
						<el-button
							v-if="canPageDelete"
							type="text"
							icon="el-icon-delete"
							size="mini"
							class="red"
							@click.native="handleDelete(scope.row)"
						>删除</el-button>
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
					:merchant-create="true"
					:merchant-id="googleAuthData.merchant_id"
					:merchant-admin-account="googleAuthData.account"
					:merchant-admin-password="googleAuthData.password"
				/>
			</div>
			<div>
				<edit-view
					:show.sync="dialog0.show"
					:prop_data="dialog0"
					@getTableData="getTableData"
					@created="onMerchantCreated"
				/>
			</div>
		</div>
	</div>
</template>

<script>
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
				merchant_id: '',
				account: '',
				password: '',
			},
			filters: {
				merchant_name: '',
				state: '',
			},
		}
	},
	computed: {
		...mapGetters(['options']),
	},
	created() {
		this.getTableData()
	},
	methods: {
		getTableData(next) {
			const data = this.getQueryData()
			delete data.page
			delete data.page_size
			this.$post('/v1/MerchantList', data).then((result) => {
				this.table_data = result.data || []
				this.pagination = false
				this.$nextTick(() => {
					if (this.$refs.table_middle) {
						this.table_hight = this.$refs.table_middle.offsetHeight
					}
				})
				if (next) next()
			})
		},
		AddItem(index, next) {
			if (index === 0) next('添加商户')
		},
		ModifyItem(index, next) {
			if (index === 0) next('编辑商户')
		},
		DeleteItem(item) {
			this.$confirm(
				`删除商户「${item.merchant_name}」将同时删除该商户下全部管理员账号与角色，是否继续？`,
				'提示',
				{ type: 'warning' }
			).then(() => {
				this.$post('/v1/MerchantDelete', { merchant_id: item.merchant_id }).then(() => {
					this.$message.success('删除成功')
					this.$store.dispatch('app/refreshOptions')
					this.getTableData()
				})
			}).catch(() => {})
		},
		onMerchantCreated(payload) {
			if (!payload) return
			this.googleAuthData = {
				qr_code: payload.qr_code || '',
				secret: payload.secret || '',
				merchant_id: payload.merchant_id || '',
				account: payload.account || '',
				password: payload.password || '',
			}
			this.$store.dispatch('app/refreshOptions')
			this.$nextTick(() => {
				this.googleAuthVisible = true
			})
		},
	},
}
</script>
