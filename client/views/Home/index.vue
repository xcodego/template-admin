<template>
	<div class="home-page">
		<div class="home-shell" v-loading="loading">
			<section class="home-hero">
				<div class="home-hero__glow home-hero__glow--a"></div>
				<div class="home-hero__glow home-hero__glow--b"></div>
				<div class="home-hero__grid"></div>
				<div class="home-hero__content">
					<div class="home-avatar" :class="{ 'is-online': isEnabled }">
						<span>{{ avatarLetter }}</span>
						<em class="home-avatar__ring"></em>
					</div>
					<div class="home-hero__meta">
						<p class="home-kicker">控制台 · 当前会话</p>
						<h1 class="home-title">{{ profile.account || '—' }}</h1>
						<p class="home-subtitle">
							{{ profile.role_name || '未分配角色' }}
							<template v-if="!IsMerchant()">
								<span class="home-dot">·</span>
								{{ merchantLabel }}
							</template>
						</p>
						<div class="home-badges">
							<span class="home-badge" :class="isEnabled ? 'is-ok' : 'is-off'">
								<i class="home-badge__dot"></i>
								{{ StateDisableEnable(profile.state) || '未知' }}
							</span>
							<span class="home-badge is-soft">登录 {{ profile.login_count != null ? profile.login_count : '—' }} 次</span>
							<span class="home-badge is-soft" v-if="profile.login_ip">IP {{ profile.login_ip }}</span>
						</div>
					</div>
				</div>
			</section>

			<section class="home-panels">
				<div class="home-panel home-panel--info">
					<div class="home-panel__head">
						<span class="home-panel__title">账号档案</span>
						<span class="home-panel__hint">只读概览</span>
					</div>
					<div class="home-stats">
						<div class="home-stat">
							<span class="home-stat__label">最近登录</span>
							<span class="home-stat__value">{{ TimeFormat(profile.login_time) || '—' }}</span>
						</div>
						<div class="home-stat">
							<span class="home-stat__label">登录 IP</span>
							<span class="home-stat__value home-stat__value--mono">{{ profile.login_ip || '—' }}</span>
						</div>
						<div class="home-stat">
							<span class="home-stat__label">创建时间</span>
							<span class="home-stat__value">{{ TimeFormat(profile.create_time) || '—' }}</span>
						</div>
						<div class="home-stat" v-if="!IsMerchant()">
							<span class="home-stat__label">所属商户</span>
							<span class="home-stat__value">{{ merchantLabel }}</span>
						</div>
						<div class="home-stat home-stat--wide" v-if="profile.memo">
							<span class="home-stat__label">备注</span>
							<span class="home-stat__value">{{ profile.memo }}</span>
						</div>
					</div>
				</div>

				<div class="home-panel home-panel--actions">
					<div class="home-panel__head">
						<span class="home-panel__title">安全操作</span>
						<span class="home-panel__hint">敏感变更后需重新登录</span>
					</div>
					<div class="home-actions">
						<button type="button" class="home-action home-action--primary" @click="openPasswordDialog">
							<span class="home-action__icon el-icon-lock"></span>
							<span class="home-action__body">
								<strong>修改登录密码</strong>
								<small>更新后立即失效当前会话</small>
							</span>
							<span class="home-action__arrow el-icon-arrow-right"></span>
						</button>
						<button type="button" class="home-action home-action--accent" @click="changeVerifySecret">
							<span class="home-action__icon el-icon-key"></span>
							<span class="home-action__body">
								<strong>修改验证码秘钥</strong>
								<small>重置谷歌验证器绑定</small>
							</span>
							<span class="home-action__arrow el-icon-arrow-right"></span>
						</button>
						<button type="button" class="home-action home-action--danger" @click="logout">
							<span class="home-action__icon el-icon-switch-button"></span>
							<span class="home-action__body">
								<strong>退出登录</strong>
								<small>结束当前后台会话</small>
							</span>
							<span class="home-action__arrow el-icon-arrow-right"></span>
						</button>
					</div>
				</div>
			</section>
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
			return found ? found.value : id || '—'
		},
		avatarLetter() {
			const account = (this.profile.account || '').trim()
			return account ? account.charAt(0).toUpperCase() : '?'
		},
		isEnabled() {
			return Number(this.profile.state) === 1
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
	--home-ink: #0b1220;
	--home-muted: #7b879c;
	--home-line: rgba(15, 23, 42, 0.08);
	--home-blue: #1890ff;
	--home-cyan: #22d3ee;
	--home-mint: #34d399;
	padding: 20px 24px 28px;
	min-height: calc(100vh - 84px);
	background:
		radial-gradient(1200px 480px at 12% -10%, rgba(24, 144, 255, 0.12), transparent 55%),
		radial-gradient(900px 420px at 100% 0%, rgba(34, 211, 238, 0.1), transparent 50%),
		linear-gradient(180deg, #f4f7fb 0%, #eef2f7 100%);
}

.home-shell {
	max-width: 1080px;
	margin: 0 auto;
	animation: home-enter 0.55s ease both;
}

.home-hero {
	position: relative;
	overflow: hidden;
	border-radius: 20px;
	padding: 28px 32px;
	color: #e8eef8;
	background:
		linear-gradient(135deg, #0b1220 0%, #122033 48%, #0f2744 100%);
	box-shadow:
		0 24px 48px rgba(11, 18, 32, 0.22),
		inset 0 1px 0 rgba(255, 255, 255, 0.06);
}

.home-hero__glow {
	position: absolute;
	border-radius: 50%;
	filter: blur(40px);
	pointer-events: none;
}

.home-hero__glow--a {
	width: 280px;
	height: 280px;
	top: -120px;
	right: -40px;
	background: rgba(24, 144, 255, 0.45);
	animation: home-float 8s ease-in-out infinite;
}

.home-hero__glow--b {
	width: 220px;
	height: 220px;
	bottom: -120px;
	left: 18%;
	background: rgba(34, 211, 238, 0.28);
	animation: home-float 10s ease-in-out infinite reverse;
}

.home-hero__grid {
	position: absolute;
	inset: 0;
	background-image:
		linear-gradient(rgba(255, 255, 255, 0.04) 1px, transparent 1px),
		linear-gradient(90deg, rgba(255, 255, 255, 0.04) 1px, transparent 1px);
	background-size: 28px 28px;
	mask-image: linear-gradient(180deg, rgba(0, 0, 0, 0.55), transparent 85%);
	pointer-events: none;
}

.home-hero__content {
	position: relative;
	z-index: 1;
	display: flex;
	align-items: center;
	gap: 22px;
}

.home-avatar {
	position: relative;
	width: 84px;
	height: 84px;
	flex-shrink: 0;
	border-radius: 24px;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: 34px;
	font-weight: 700;
	letter-spacing: 0.02em;
	color: #fff;
	background: linear-gradient(145deg, #1d8fff, #0ea5e9 55%, #22d3ee);
	box-shadow: 0 12px 28px rgba(14, 165, 233, 0.35);
}

.home-avatar__ring {
	position: absolute;
	inset: -5px;
	border-radius: 28px;
	border: 1px solid rgba(255, 255, 255, 0.28);
	pointer-events: none;
}

.home-avatar.is-online::after {
	content: '';
	position: absolute;
	right: -2px;
	bottom: -2px;
	width: 16px;
	height: 16px;
	border-radius: 50%;
	background: var(--home-mint);
	border: 3px solid #0b1220;
	box-shadow: 0 0 0 0 rgba(52, 211, 153, 0.55);
	animation: home-pulse 2.2s ease-out infinite;
}

.home-kicker {
	margin: 0 0 6px;
	font-size: 12px;
	letter-spacing: 0.16em;
	text-transform: uppercase;
	color: rgba(186, 210, 240, 0.72);
}

.home-title {
	margin: 0;
	font-size: 32px;
	line-height: 1.15;
	font-weight: 700;
	letter-spacing: 0.01em;
}

.home-subtitle {
	margin: 8px 0 0;
	font-size: 14px;
	color: rgba(210, 224, 242, 0.82);
}

.home-dot {
	margin: 0 6px;
	opacity: 0.55;
}

.home-badges {
	display: flex;
	flex-wrap: wrap;
	gap: 8px;
	margin-top: 16px;
}

.home-badge {
	display: inline-flex;
	align-items: center;
	gap: 6px;
	height: 28px;
	padding: 0 12px;
	border-radius: 999px;
	font-size: 12px;
	border: 1px solid rgba(255, 255, 255, 0.12);
	background: rgba(255, 255, 255, 0.06);
	backdrop-filter: blur(8px);
}

.home-badge.is-ok {
	color: #bbf7d0;
	border-color: rgba(52, 211, 153, 0.35);
	background: rgba(52, 211, 153, 0.12);
}

.home-badge.is-off {
	color: #fecaca;
	border-color: rgba(248, 113, 113, 0.35);
	background: rgba(248, 113, 113, 0.12);
}

.home-badge.is-soft {
	color: rgba(226, 236, 250, 0.9);
}

.home-badge__dot {
	width: 7px;
	height: 7px;
	border-radius: 50%;
	background: currentColor;
}

.home-panels {
	display: grid;
	grid-template-columns: 1.15fr 0.85fr;
	gap: 18px;
	margin-top: 18px;
}

.home-panel {
	border-radius: 18px;
	background: rgba(255, 255, 255, 0.82);
	border: 1px solid rgba(255, 255, 255, 0.7);
	box-shadow: 0 10px 30px rgba(15, 23, 42, 0.06);
	backdrop-filter: blur(10px);
	padding: 20px 22px 22px;
	animation: home-enter 0.65s ease both;
	animation-delay: 0.08s;
}

.home-panel--actions {
	animation-delay: 0.16s;
}

.home-panel__head {
	display: flex;
	align-items: baseline;
	justify-content: space-between;
	gap: 12px;
	margin-bottom: 16px;
}

.home-panel__title {
	font-size: 15px;
	font-weight: 700;
	color: var(--home-ink);
}

.home-panel__hint {
	font-size: 12px;
	color: var(--home-muted);
}

.home-stats {
	display: grid;
	grid-template-columns: 1fr 1fr;
	gap: 12px;
}

.home-stat {
	padding: 14px 14px 12px;
	border-radius: 14px;
	background: linear-gradient(180deg, #f8fbff, #f3f7fc);
	border: 1px solid var(--home-line);
}

.home-stat--wide {
	grid-column: 1 / -1;
}

.home-stat__label {
	display: block;
	font-size: 12px;
	color: var(--home-muted);
	margin-bottom: 6px;
}

.home-stat__value {
	display: block;
	font-size: 14px;
	font-weight: 600;
	color: #1f2937;
	word-break: break-all;
	line-height: 1.45;
}

.home-stat__value--mono {
	font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
	letter-spacing: 0.02em;
}

.home-actions {
	display: flex;
	flex-direction: column;
	gap: 10px;
}

.home-action {
	display: flex;
	align-items: center;
	gap: 12px;
	width: 100%;
	padding: 14px 14px;
	border-radius: 14px;
	border: 1px solid transparent;
	cursor: pointer;
	text-align: left;
	transition: transform 0.18s ease, box-shadow 0.18s ease, border-color 0.18s ease;
}

.home-action:hover {
	transform: translateY(-1px);
}

.home-action:active {
	transform: translateY(0);
}

.home-action__icon {
	width: 40px;
	height: 40px;
	border-radius: 12px;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	font-size: 18px;
	flex-shrink: 0;
}

.home-action__body {
	flex: 1;
	min-width: 0;
	display: flex;
	flex-direction: column;
	gap: 2px;
}

.home-action__body strong {
	font-size: 14px;
	font-weight: 700;
}

.home-action__body small {
	font-size: 12px;
	opacity: 0.72;
}

.home-action__arrow {
	font-size: 14px;
	opacity: 0.55;
}

.home-action--primary {
	background: linear-gradient(135deg, rgba(24, 144, 255, 0.12), rgba(14, 165, 233, 0.08));
	border-color: rgba(24, 144, 255, 0.2);
	color: #0b4f8a;
}

.home-action--primary:hover {
	box-shadow: 0 10px 22px rgba(24, 144, 255, 0.14);
}

.home-action--primary .home-action__icon {
	background: linear-gradient(145deg, #1890ff, #0ea5e9);
	color: #fff;
}

.home-action--accent {
	background: linear-gradient(135deg, rgba(16, 185, 129, 0.1), rgba(34, 211, 238, 0.08));
	border-color: rgba(16, 185, 129, 0.18);
	color: #065f46;
}

.home-action--accent:hover {
	box-shadow: 0 10px 22px rgba(16, 185, 129, 0.12);
}

.home-action--accent .home-action__icon {
	background: linear-gradient(145deg, #10b981, #22d3ee);
	color: #fff;
}

.home-action--danger {
	background: linear-gradient(135deg, rgba(255, 73, 73, 0.08), rgba(248, 113, 113, 0.06));
	border-color: rgba(255, 73, 73, 0.16);
	color: #9f1239;
}

.home-action--danger:hover {
	box-shadow: 0 10px 22px rgba(255, 73, 73, 0.1);
}

.home-action--danger .home-action__icon {
	background: linear-gradient(145deg, #ff4949, #f87171);
	color: #fff;
}

@keyframes home-enter {
	from {
		opacity: 0;
		transform: translateY(12px);
	}
	to {
		opacity: 1;
		transform: translateY(0);
	}
}

@keyframes home-float {
	0%,
	100% {
		transform: translate3d(0, 0, 0);
	}
	50% {
		transform: translate3d(-18px, 12px, 0);
	}
}

@keyframes home-pulse {
	0% {
		box-shadow: 0 0 0 0 rgba(52, 211, 153, 0.55);
	}
	70% {
		box-shadow: 0 0 0 10px rgba(52, 211, 153, 0);
	}
	100% {
		box-shadow: 0 0 0 0 rgba(52, 211, 153, 0);
	}
}

@media (max-width: 900px) {
	.home-panels {
		grid-template-columns: 1fr;
	}
}

@media (max-width: 640px) {
	.home-page {
		padding: 12px;
	}

	.home-hero {
		padding: 22px 18px;
		border-radius: 16px;
	}

	.home-hero__content {
		flex-direction: column;
		align-items: flex-start;
	}

	.home-title {
		font-size: 26px;
	}

	.home-stats {
		grid-template-columns: 1fr;
	}
}
</style>
