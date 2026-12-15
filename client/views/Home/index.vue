<template>
	<div class="home-page">
		<div class="home-card">
			<div class="home-card__title">个人信息</div>
			<div class="home-card__body" v-loading="loading">
				<div class="info-row">
					<span class="info-label">账号</span>
					<span class="info-value">{{ profile.account || '--' }}</span>
				</div>
				<div class="info-row">
					<span class="info-label">角色</span>
					<span class="info-value">{{ profile.role_name || '--' }}</span>
				</div>
				<div class="info-row" v-if="!IsMerchant()">
					<span class="info-label">所属商户</span>
					<span class="info-value">{{ merchantLabel }}</span>
				</div>
				<div class="info-row">
					<span class="info-label">状态</span>
					<span class="info-value" :class="StateClass(profile.state)">
						{{ StateDisableEnable(profile.state) }}
					</span>
				</div>
				<div class="info-row">
					<span class="info-label">最近登录</span>
					<span class="info-value">{{ TimeFormat(profile.login_time) || '--' }}</span>
				</div>
				<div class="info-row">
					<span class="info-label">登录 IP</span>
					<span class="info-value">{{ profile.login_ip || '--' }}</span>
				</div>
				<div class="info-row">
					<span class="info-label">登录次数</span>
					<span class="info-value">{{ profile.login_count != null ? profile.login_count : '--' }}</span>
				</div>
				<div class="info-row">
					<span class="info-label">创建时间</span>
					<span class="info-value">{{ TimeFormat(profile.create_time) || '--' }}</span>
				</div>
				<div class="info-row" v-if="profile.memo">
					<span class="info-label">备注</span>
					<span class="info-value">{{ profile.memo }}</span>
				</div>
			</div>
			<div class="home-card__actions">
				<el-button type="primary" @click="openPasswordDialog">修改登录密码</el-button>
				<el-button type="primary" plain @click="changeVerifySecret">修改验证码秘钥</el-button>
				<el-button type="danger" plain @click="logout">退出登录</el-button>
			</div>
		</div>

		<el-dialog
			title="修改密码"
			:visible.sync="passwordDialog"
			width="420px"
			center
			@closed="resetPasswordForm"
		>
			<el-form label-width="90px">
				<el-form-item label="旧密码">
					<el-input v-model="oldPassword" show-password autocomplete="off"></el-input>
				</el-form-item>
				<el-form-item label="新密码">
					<el-input v-model="newPassword" show-password autocomplete="off"></el-input>
				</el-form-item>
			</el-form>
			<span slot="footer" class="dialog-footer">
				<el-button @click="passwordDialog = false">取消</el-button>
				<el-button type="primary" @click="submitPassword">确定</el-button>
			</span>
		</el-dialog>

		<google-auth-secret-dialog
			:show.sync="googleAuthVisible"
			:qr-code="googleAuthData.qr_code"
			:secret="googleAuthData.secret"
			@saved="afterVerifySecretClosed"
		/>
	</div>
</template>

<script>
import options from '@/script/options'
import GoogleAuthSecretDialog from '@/components/GoogleAuthSecretDialog.vue'
import { mapGetters } from 'vuex'

export default {
	extends: options,
	components: { GoogleAuthSecretDialog },
	data() {
		return {
			loading: false,
			profile: {},
			passwordDialog: false,
			oldPassword: '',
			newPassword: '',
			googleAuthVisible: false,
			googleAuthData: {
				qr_code: '',
				secret: '',
			},
			needReloginAfterSecret: false,
		}
	},
	computed: {
		...mapGetters(['options']),
		merchantLabel() {
			const id = this.profile.merchant_id
			if (id === 1 || id === '1') return '总控后台'
			const merchants = (this.options && this.options.merchants) || []
			const found = merchants.find((m) => String(m.key) === String(id))
			return found ? found.value : id || '--'
		},
	},
	created() {
		this.loadProfile()
	},
	methods: {
		loadProfile() {
			this.loading = true
			this.$post('/v1/AdminUserProfile', {}, { noloading: true })
				.then((data) => {
					this.profile = data || {}
				})
				.finally(() => {
					this.loading = false
				})
		},
		openPasswordDialog() {
			this.resetPasswordForm()
			this.passwordDialog = true
		},
		resetPasswordForm() {
			this.oldPassword = ''
			this.newPassword = ''
		},
		submitPassword() {
			if (!this.oldPassword) {
				this.$message.error('请输入旧密码')
				return
			}
			if (!this.newPassword) {
				this.$message.error('请输入新密码')
				return
			}
			if (this.oldPassword === this.newPassword) {
				this.$message.error('新密码不能与旧密码相同')
				return
			}
			this.$post('/v1/AdminUserChangePassword', {
				old_password: this.oldPassword,
				new_password: this.newPassword,
			}).then(() => {
				this.passwordDialog = false
				this.$message.success('密码修改成功，请重新登录')
				this.clearSessionAndGoLogin()
			})
		},
		changeVerifySecret() {
			this.$confirm('重置后需重新绑定谷歌验证器，并重新登录。是否继续？', '修改验证码秘钥', {
				type: 'warning',
				confirmButtonText: '继续',
				cancelButtonText: '取消',
			}).then(() => {
				this.$post('/v1/AdminUserChangeVerifySecret', {}).then((result) => {
					this.googleAuthData = {
						qr_code: result.qr_code || '',
						secret: result.secret || '',
					}
					this.needReloginAfterSecret = true
					this.googleAuthVisible = true
				})
			}).catch(() => {})
		},
		afterVerifySecretClosed() {
			if (!this.needReloginAfterSecret) return
			this.needReloginAfterSecret = false
			this.$message.success('秘钥已更新，请重新登录')
			this.clearSessionAndGoLogin()
		},
		logout() {
			this.$confirm('确定退出登录？', '提示', {
				type: 'warning',
				confirmButtonText: '退出',
				cancelButtonText: '取消',
			}).then(() => {
				this.$post('/v1/AdminUserLogout', {}).then(() => {
					this.clearSessionAndGoLogin()
				}).catch(() => {
					this.clearSessionAndGoLogin()
				})
			}).catch(() => {})
		},
		clearSessionAndGoLogin() {
			sessionStorage.removeItem('userinfo')
			sessionStorage.removeItem('x-token')
			sessionStorage.removeItem('ret')
			this.$router.push({ path: '/login' })
		},
	},
}
</script>

<style scoped>
.home-page {
	padding: 24px;
}

.home-card {
	max-width: 720px;
	background: #fff;
	border: 1px solid #ebeef5;
	border-radius: 4px;
	padding: 24px 28px 28px;
}

.home-card__title {
	font-size: 18px;
	font-weight: 600;
	color: #303133;
	margin-bottom: 20px;
}

.info-row {
	display: flex;
	align-items: flex-start;
	padding: 10px 0;
	border-bottom: 1px solid #f2f3f5;
	font-size: 14px;
	line-height: 1.5;
}

.info-row:last-child {
	border-bottom: none;
}

.info-label {
	width: 100px;
	flex-shrink: 0;
	color: #909399;
}

.info-value {
	color: #303133;
	word-break: break-all;
}

.home-card__actions {
	margin-top: 24px;
	display: flex;
	flex-wrap: wrap;
	gap: 12px;
}
</style>
