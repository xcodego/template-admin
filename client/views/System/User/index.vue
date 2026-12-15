<template>
	<div class="table_container" ref="table_container">
		<div class="table_header" ref="table_header">
			<el-form :inline="true" :model="filters">
				<el-form-item label="">
					<el-input v-model="filters.account" placeholder="账号" style="width: 150px" clearable></el-input>
				</el-form-item>
				<!-- <el-form-item label="">
					<el-input v-model="filters.role_name" placeholder="角色" style="width: 150px" clearable></el-input>
				</el-form-item> -->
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
				<el-form-item label="">
					<el-date-picker v-model="filters.LoginDateTimeRange" type="datetimerange"
						:default-time="['00:00:00', '23:59:59']" value-format="yyyy-MM-dd HH:mm:ss"
						range-separator="至" start-placeholder="登录开始" end-placeholder="登录结束" clearable>
					</el-date-picker>
				</el-form-item>
				<el-form-item>
					<el-button type="primary" icon="el-icon-search" v-on:click="handleQuery"
						class="search">查询</el-button>
					<el-button v-if="canPageAdd" type="primary" icon="el-icon-plus" class="mr10 search"
						@click="handleAdd(0)">添加</el-button>
				</el-form-item>
			</el-form>
		</div>
		<div class="table_middle" ref="table_middle">
			<el-table :data="pagedTableData" border class="table" :max-height="table_hight" :highlight-current-row="true">
				<el-table-column align="center" prop="id" label="Id" width="100"></el-table-column>
				<el-table-column align="center" prop="account" label="账号" width="100"></el-table-column>
				<el-table-column
					align="center"
					prop="merchant_id"
					label="所属商户"
					v-if="!IsMerchant()"
					width="100">
					<template slot-scope="scope">
						<span>{{ scope.row.merchant_id === 1 ? '总控后台' : getMerchantNames(scope.row.merchant_id) }}</span>

					</template>
				</el-table-column>
				<el-table-column align="center" prop="role_name" label="角色" width="120"></el-table-column>
				<el-table-column align="center" label="状态" width="100">
					<template slot-scope="scope">
						<span :class="StateClass(scope.row.state)">{{ StateDisableEnable(scope.row.state)
						}}</span>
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
							<span class="el-dropdown-link">操作<i class="el-icon-arrow-down el-icon--right"></i> </span>
							<el-dropdown-menu slot="dropdown">
								<el-dropdown-item v-if="canPageEdit" @click.native="handleEdit(scope.row, 0)">编辑</el-dropdown-item>
								<el-dropdown-item v-if="canPageChangeVerify" @click.native="handleEdit(scope.row, 1)">重置谷歌秘钥</el-dropdown-item>
								<el-dropdown-item v-if="canPageDelete" @click.native="handleDelete(scope.row)"
									class="red">删除账号</el-dropdown-item>
							</el-dropdown-menu>
						</el-dropdown>
					</template>
				</el-table-column>

			</el-table>
		</div>
		<div class="table_footer" ref="table_footer">
			<div class="pagination" v-show="showPage">
				<el-pagination style="margin-right: 10px" background layout="sizes,total, prev, pager, next, jumper"
					@size-change="PageSizeChange" :current-page="page" @current-change="PageChange"
					:page-sizes="page_sizes" :total="table_data.length" :page-size="page_size"></el-pagination>
			</div>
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
			showPage: true,
			isInit: true,
			googleAuthVisible: false,
			googleAuthData: {
				qr_code: '',
				secret: '',
			},
			filters: {
				merchant_id: "",
				account: "",
				// role_name: "",
				LoginDateTimeRange: null,
				merchant_ids: [],
			},
			page: 1,
			page_size: 20,
			page_sizes: [10, 20, 50, 100],
			table_data: [],
			merchantsOptions: [],
		}
	},
	computed: {
		...mapGetters(['options']),
		canShowUserActions() {
			return this.canPageEdit || this.canPageChangeVerify || this.canPageDelete
		},
		pagedTableData() {
			const start = (this.page - 1) * this.page_size;
			const end = start + this.page_size;
			return this.table_data.slice(start, end);
		},
	},
	created() {
		this.getTableData()
	},
	mounted() {
		const options = this.mapMerchantOptions(this.options.merchants)
		// 插入“总控后台”到第一个（key为1，value随实际需求）
		options.unshift({ key: 1, value: '总控后台', id: 1, name: '总控后台' })
		this.merchantsOptions = options
	},
	watch: {
		filters: {
			deep: true,
			handler() {
				if (this.isInit) return;
				this.showPage = false;
				this.page = 1;
			}
		}
	},
	methods: {
		getTableData() {
			let data = this.getQueryData()
			delete data.page;
			delete data.page_size;
			this.$post('/v1/AdminUserList', data).then((result) => {
				this.table_data = result.data || []
				this.applyListTotal(result)
				this.table_hight = this.$refs.table_middle.offsetHeight;
				this.isInit = false;
				this.showPage = this.table_data.length > 0;
				this.page = 1;  // Reset to first page when data updates
			})
		},
		PageSizeChange(val) {
			this.page_size = val;
			this.page = 1; // reset to first page if page size changes
		},
		PageChange(val) {
			this.page = val;
		},
		// 所属商户显示
		getMerchantNames(val) {
			const merchants = this.options.merchants || []
			if (val === undefined || val === null || val === '') return ''
			// 单个
			if (typeof val === 'number' || (typeof val === 'string' && val !== '')) {
				const found = merchants.find(m => String(m.key) === String(val))
				return found ? found.value : val
			}
			return val
		},
		ModifyItem(index, next, item) {
			if (index == 0) next('编辑账号')
			if (index == 1) {
				let data = { id: item.id }
				this.$post('/v1/AdminUserChangeVerifySecretEx', data, { google: true }).then((result) => {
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
			this.$post('/v1/AdminUserDelete', { id: item.id }, { google: true }).then(() => {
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

.el-icon-arrow-down {
	font-size: 12px;
}
</style>
