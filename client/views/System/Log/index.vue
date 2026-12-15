<template>
	<div class="table_container" ref="table_container">
		<div class="table_header" ref="table_header">
			<el-form :inline="true" :model="filters">
				<!-- <el-form-item label="" v-show="!IsMerchant()">
					<el-select v-model="filters.merchant_id" style="width: 120px" clearable placeholder="商户"
						v-if="!IsMerchant()">
						<el-option v-for="item in options.merchants" :key="item.key" :label="item.value"
							:value="Number(item.key)"></el-option>
					</el-select>
				</el-form-item> -->
				<el-form-item label="">
					<el-input v-model="filters.account" placeholder="管理员" style="width: 150px" clearable></el-input>
				</el-form-item>
				<el-form-item label="">
					<el-input v-model="filters.req_path" placeholder="请求路径" style="width: 170px" clearable></el-input>
				</el-form-item>
				<!-- <el-form-item label="">
					<el-input v-model="filters.req_data" placeholder="请求内容,模糊搜索" style="width: 170px"
						clearable></el-input>
				</el-form-item> -->
				<el-form-item label="">
					<el-date-picker
						v-model="filters.DateTimeRange"
						type="datetimerange"
						:default-time="['00:00:00', '23:59:59']"
						value-format="yyyy-MM-dd HH:mm:ss"
						range-separator="至"
						start-placeholder="开始日期"
						end-placeholder="结束日期"
						clearable
					/>
				</el-form-item>
				<el-form-item>
					<el-button type="primary" icon="el-icon-search" @click="handleQuery" class="search">查询</el-button>
				</el-form-item>
			</el-form>
		</div>
		<div class="table_middle" ref="table_middle">
			<el-table :data="table_data" border class="table" :max-height="table_hight" :highlight-current-row="true">
				<el-table-column align="center" prop="id" label="Id" width="150"></el-table-column>
				<el-table-column align="center" prop="account" label="管理员" width="100"></el-table-column>
				<!-- <el-table-column align="center" prop="merchant_id" label="商户" width="100">
					<template slot-scope="scope">
						<span>{{ Merchant(scope.row.merchant_id) }}</span>
					</template>
				</el-table-column> -->
				<el-table-column align="left" prop="req_path" label="请求路径" width="200"></el-table-column>
				<el-table-column align="center" prop="ip" label="ip" width="150"></el-table-column>
				<el-table-column align="left" prop="create_time" label="时间">
					<template slot-scope="scope">{{ TimeFormat(scope.row.create_time) }}</template>
				</el-table-column>
				<!-- <el-table-column label="请求参数" min-width="300" class-name="last-column">
					<template slot-scope="scope">
						<span type="text" style="cursor: pointer" @click="copy(scope.row.req_data)"> {{
							scope.row.req_data
						}}</span>
					</template>
				</el-table-column> -->
			</el-table>
		</div>
		<div class="table_footer" ref="table_footer" v-show="pagination">
			<div class="pagination">
				<el-pagination style="margin-right: 10px" background layout="sizes,total, prev, pager, next, jumper"
					@size-change="PageSizeChange" :current-page="page" @current-change="PageChange"
					:page-sizes="page_sizes" :total="total" :page-size="page_size"></el-pagination>
			</div>
		</div>
	</div>
</template>
<script>
import '@/styles/main.css'
import base from '@/script/base'
import moment from 'moment'
export default {
	extends: base,
	data() {
		return {
			filters: {
				account: '',
				req_path: '',
				DateTimeRange: [
					moment().startOf('day').format('YYYY-MM-DD HH:mm:ss'),
					moment().endOf('day').format('YYYY-MM-DD HH:mm:ss'),
				],
			},
		}
	},
	created() {
		this.getTableData()
	},
	methods: {
		getTableData(next) {
			let data = this.getQueryData()
			this.$post('/v1/AdminLogList', data).then((result) => {
				this.table_data = result.data || []
				this.total = Number(result.total) || 0
				this.pagination = true
				this.$nextTick(() => {
					if (this.$refs.table_middle) {
						this.table_hight = this.$refs.table_middle.offsetHeight
					}
				})
				if (next) next()
			})
		},
	},
}
</script>


<style>
.last-column .cell {
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}
</style>