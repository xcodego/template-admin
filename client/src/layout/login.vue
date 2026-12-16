/* eslint-disable */
<template>
	<div class="login-page">
		<div class="login-bg">
			<div class="login-bg__glow login-bg__glow--a"></div>
			<div class="login-bg__glow login-bg__glow--b"></div>
			<div class="login-bg__glow login-bg__glow--c"></div>
			<div class="login-bg__grid"></div>
			<div class="login-bg__orbits">
				<span></span>
				<span></span>
				<span></span>
			</div>
		</div>

		<div class="login-shell">
			<section class="login-brand">
				<div class="login-brand__mark">A</div>
				<div class="login-brand__copy">
					<p class="login-brand__kicker">Admin Console</p>
					<h1 class="login-brand__title">管理后台</h1>
					<p class="login-brand__desc">安全登录 · 会话鉴权 · 谷歌二次验证</p>
				</div>
				<ul class="login-brand__points">
					<li><i class="el-icon-lock"></i> 账号密码校验</li>
					<li><i class="el-icon-key"></i> 动态验证码确认</li>
					<li><i class="el-icon-monitor"></i> 角色权限隔离</li>
				</ul>
			</section>

			<section class="login-card">
				<div class="login-card__shine"></div>
				<div class="login-card__head">
					<h2>欢迎回来</h2>
					<p>请输入账号与密码继续</p>
				</div>

				<el-form ref="loginForm" class="login-form" autocomplete="on" label-position="left" @submit.native.prevent>
					<div class="login-field">
						<label>账号</label>
						<div class="login-input">
							<span class="login-input__icon">
								<svg-icon icon-class="user" />
							</span>
							<el-input
								ref="Account"
								v-model="Account"
								placeholder="请输入用户名"
								name="username"
								type="text"
								tabindex="1"
								autocomplete="username"
								@keyup.enter.native="handleLogin"
							/>
						</div>
					</div>

					<div class="login-field">
						<label>密码</label>
						<div class="login-input">
							<span class="login-input__icon">
								<svg-icon icon-class="password" />
							</span>
							<el-input
								key="password"
								ref="Password"
								v-model="Password"
								type="password"
								placeholder="请输入密码"
								name="password"
								tabindex="2"
								autocomplete="current-password"
								@keyup.enter.native="handleLogin"
							/>
						</div>
					</div>

					<button
						type="button"
						class="login-submit"
						:class="{ 'is-loading': loginLoading }"
						:disabled="loginLoading"
						@click="handleLogin"
					>
						<span class="login-submit__glow"></span>
						<span class="login-submit__text">{{ loginLoading ? '登录中…' : '登 录' }}</span>
					</button>
				</el-form>

				<p class="login-card__tip">登录时将要求输入谷歌验证码</p>
			</section>
		</div>
	</div>
</template>

<script>
import { isStringAndNotEmpty } from '@/script/utils'
import request from '@/script/request'
const ACCOUNT_KEY = 'admin_account'
const PASSWORD_KEY = 'admin_password'

export default {
	name: 'Login',
	data() {
		return {
			Account: '',
			Password: '',
			loginLoading: false,
		}
	},

	created() {
		// 改密/改秘钥等会留下 verify-code，进登录页必须清掉，否则点登录会直接 return。
		sessionStorage.removeItem('ret')
		this.restoreCredentials()
	},
	activated() {
		this.restoreCredentials()
	},
	mounted() {
		// 避免橡皮筋滚动露出 html/body 白底。
		document.documentElement.classList.add('login-lock')
		document.body.classList.add('login-lock')
		this.$nextTick(() => {
			if (!this.Account) {
				this.$refs.Account && this.$refs.Account.focus()
			} else if (!this.Password) {
				this.$refs.Password && this.$refs.Password.focus()
			}
		})
	},
	destroyed() {
		document.documentElement.classList.remove('login-lock')
		document.body.classList.remove('login-lock')
	},
	methods: {
		restoreCredentials() {
			this.Account = localStorage.getItem(ACCOUNT_KEY) || ''
			this.Password = localStorage.getItem(PASSWORD_KEY) || ''
		},
		rememberCredentials() {
			localStorage.setItem(ACCOUNT_KEY, this.Account)
			localStorage.setItem(PASSWORD_KEY, this.Password)
		},
		handleLogin() {
			if (this.loginLoading) return
			if (!isStringAndNotEmpty(this.Account)) return this.$message.error('请填写账号')
			if (!isStringAndNotEmpty(this.Password)) return this.$message.error('请填写密码')

			this.loginLoading = true
			const logindata = {
				account: this.Account,
				password: this.Password,
			}
			// Options 需 token，登录成功后再拉。
			this.$store.dispatch('user/login', logindata).then(() => {
				this.rememberCredentials()
				this.$message.success('登录成功')
				request.post('/v1/Options', {}).then((options) => {
					this.$store.dispatch('app/setOptions', options).then(() => {
						request.post('/v1/AdminUserAuth', {}).then((data) => {
							this.$store.dispatch('app/setAuth', data.role_data).then(() => {
								sessionStorage.removeItem('ret')
								this.$router.push({ path: '/home' })
							}).finally(() => {
								this.loginLoading = false
							})
						}).catch(() => {
							this.loginLoading = false
						})
					}).catch(() => {
						this.loginLoading = false
					})
				}).catch(() => {
					this.loginLoading = false
				})
			}).catch(() => {
				this.loginLoading = false
			})
		},
	},
}
</script>

<style lang="scss">
/* 登录页锁住页面滚动，背景跟深色一致，避免上下左右拖出白边 */
html.login-lock,
body.login-lock {
	height: 100%;
	overflow: hidden;
	background: #070b14;
	overscroll-behavior: none;
}

/* Element 输入框在登录页的穿透样式 */
.login-page {
	.login-input {
		.el-input {
			width: 100%;
		}

		.el-input__inner {
			height: 48px;
			line-height: 48px;
			padding: 0 14px 0 44px;
			border: 0;
			border-radius: 12px;
			background: transparent;
			color: #e8eef8;
			caret-color: #22d3ee;
			box-shadow: none;

			&::placeholder {
				color: rgba(148, 163, 184, 0.75);
			}

			&:-webkit-autofill {
				box-shadow: 0 0 0 1000px #121c2e inset !important;
				-webkit-text-fill-color: #e8eef8 !important;
				transition: background-color 9999s ease-in-out 0s;
			}
		}

		.el-form-item,
		.el-form-item__content {
			margin: 0;
			line-height: normal;
		}
	}

	.el-form-item {
		margin-bottom: 0;
		border: 0;
		background: transparent;
	}
}
</style>

<style lang="scss" scoped>
.login-page {
	position: fixed;
	inset: 0;
	width: 100%;
	height: 100%;
	overflow-x: hidden;
	overflow-y: auto;
	overscroll-behavior: none;
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 32px 20px;
	background: #070b14;
	color: #e8eef8;
	-webkit-overflow-scrolling: touch;
}

.login-bg {
	position: fixed;
	inset: 0;
	pointer-events: none;
	overflow: hidden;
}

.login-bg__glow {
	position: absolute;
	border-radius: 50%;
	filter: blur(60px);
}

.login-bg__glow--a {
	width: 420px;
	height: 420px;
	top: -140px;
	left: -80px;
	background: rgba(24, 144, 255, 0.38);
	animation: login-float 9s ease-in-out infinite;
}

.login-bg__glow--b {
	width: 360px;
	height: 360px;
	right: -100px;
	top: 18%;
	background: rgba(34, 211, 238, 0.22);
	animation: login-float 11s ease-in-out infinite reverse;
}

.login-bg__glow--c {
	width: 480px;
	height: 480px;
	left: 30%;
	bottom: -220px;
	background: rgba(14, 165, 233, 0.18);
	animation: login-float 13s ease-in-out infinite;
}

.login-bg__grid {
	position: absolute;
	inset: 0;
	background-image:
		linear-gradient(rgba(255, 255, 255, 0.035) 1px, transparent 1px),
		linear-gradient(90deg, rgba(255, 255, 255, 0.035) 1px, transparent 1px);
	background-size: 42px 42px;
	mask-image: radial-gradient(circle at 50% 40%, #000 20%, transparent 75%);
	opacity: 0.7;
}

.login-bg__orbits {
	position: absolute;
	inset: 0;
	display: flex;
	align-items: center;
	justify-content: center;
	overflow: hidden;

	span {
		position: absolute;
		border: 1px solid rgba(148, 163, 184, 0.12);
		border-radius: 50%;
		animation: login-spin 28s linear infinite;
		max-width: 100%;
		max-height: 100%;
	}

	span:nth-child(1) {
		width: min(72vw, 620px);
		height: min(72vw, 620px);
	}

	span:nth-child(2) {
		width: min(54vw, 460px);
		height: min(54vw, 460px);
		animation-duration: 22s;
		animation-direction: reverse;
		border-color: rgba(34, 211, 238, 0.12);
	}

	span:nth-child(3) {
		width: min(36vw, 300px);
		height: min(36vw, 300px);
		animation-duration: 16s;
		border-color: rgba(24, 144, 255, 0.16);
	}
}

.login-shell {
	position: relative;
	z-index: 1;
	width: min(980px, 100%);
	display: grid;
	grid-template-columns: 1.05fr 0.95fr;
	gap: 28px;
	align-items: stretch;
	animation: login-enter 0.6s ease both;
}

.login-brand {
	display: flex;
	flex-direction: column;
	justify-content: center;
	padding: 18px 8px 18px 12px;
}

.login-brand__mark {
	width: 64px;
	height: 64px;
	border-radius: 18px;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: 28px;
	font-weight: 800;
	color: #fff;
	background: linear-gradient(145deg, #1890ff, #0ea5e9 55%, #22d3ee);
	box-shadow: 0 16px 36px rgba(14, 165, 233, 0.35);
	margin-bottom: 22px;
}

.login-brand__kicker {
	margin: 0 0 8px;
	font-size: 12px;
	letter-spacing: 0.18em;
	text-transform: uppercase;
	color: rgba(148, 163, 184, 0.9);
}

.login-brand__title {
	margin: 0;
	font-size: clamp(36px, 5vw, 52px);
	line-height: 1.08;
	font-weight: 800;
	letter-spacing: 0.02em;
	background: linear-gradient(120deg, #f8fbff 10%, #7dd3fc 55%, #38bdf8 100%);
	-webkit-background-clip: text;
	background-clip: text;
	color: transparent;
}

.login-brand__desc {
	margin: 14px 0 0;
	font-size: 15px;
	color: rgba(186, 198, 214, 0.88);
	line-height: 1.6;
}

.login-brand__points {
	list-style: none;
	margin: 28px 0 0;
	padding: 0;
	display: grid;
	gap: 12px;
}

.login-brand__points li {
	display: flex;
	align-items: center;
	gap: 10px;
	font-size: 14px;
	color: rgba(226, 232, 240, 0.88);
}

.login-brand__points i {
	width: 30px;
	height: 30px;
	border-radius: 10px;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	background: rgba(255, 255, 255, 0.06);
	border: 1px solid rgba(255, 255, 255, 0.08);
	color: #7dd3fc;
}

.login-card {
	position: relative;
	overflow: hidden;
	border-radius: 24px;
	padding: 36px 32px 28px;
	background: linear-gradient(160deg, rgba(18, 28, 46, 0.92), rgba(12, 20, 34, 0.88));
	border: 1px solid rgba(255, 255, 255, 0.1);
	box-shadow:
		0 30px 60px rgba(0, 0, 0, 0.35),
		inset 0 1px 0 rgba(255, 255, 255, 0.06);
	backdrop-filter: blur(18px);
}

.login-card__shine {
	position: absolute;
	top: -40%;
	right: -20%;
	width: 240px;
	height: 240px;
	border-radius: 50%;
	background: radial-gradient(circle, rgba(34, 211, 238, 0.22), transparent 65%);
	pointer-events: none;
}

.login-card__head {
	position: relative;
	margin-bottom: 26px;

	h2 {
		margin: 0;
		font-size: 26px;
		font-weight: 740;
		color: #f8fafc;
	}

	p {
		margin: 8px 0 0;
		font-size: 13px;
		color: rgba(148, 163, 184, 0.95);
	}
}

.login-form {
	position: relative;
}

.login-field {
	margin-bottom: 18px;

	label {
		display: block;
		margin-bottom: 8px;
		font-size: 13px;
		color: rgba(203, 213, 225, 0.92);
	}
}

.login-input {
	position: relative;
	border-radius: 14px;
	border: 1px solid rgba(148, 163, 184, 0.22);
	background: rgba(7, 11, 20, 0.45);
	transition: border-color 0.2s ease, box-shadow 0.2s ease;

	&:focus-within {
		border-color: rgba(34, 211, 238, 0.55);
		box-shadow: 0 0 0 3px rgba(34, 211, 238, 0.12);
	}
}

.login-input__icon {
	position: absolute;
	left: 14px;
	top: 50%;
	transform: translateY(-50%);
	z-index: 2;
	color: #64748b;
	font-size: 16px;
	display: inline-flex;
	align-items: center;
}

.login-submit {
	position: relative;
	overflow: hidden;
	width: 100%;
	height: 50px;
	margin-top: 8px;
	border: 0;
	border-radius: 14px;
	cursor: pointer;
	background: linear-gradient(135deg, #1890ff 0%, #0ea5e9 48%, #22d3ee 100%);
	color: #fff;
	font-size: 16px;
	font-weight: 700;
	letter-spacing: 0.18em;
	box-shadow: 0 14px 28px rgba(14, 165, 233, 0.28);
	transition: transform 0.18s ease, box-shadow 0.18s ease, filter 0.18s ease;
}

.login-submit:hover:not(:disabled) {
	transform: translateY(-1px);
	box-shadow: 0 18px 34px rgba(14, 165, 233, 0.36);
}

.login-submit:active:not(:disabled) {
	transform: translateY(0);
}

.login-submit:disabled {
	cursor: not-allowed;
	filter: saturate(0.75) brightness(0.92);
}

.login-submit__glow {
	position: absolute;
	inset: 0;
	background: linear-gradient(110deg, transparent 20%, rgba(255, 255, 255, 0.28) 45%, transparent 70%);
	transform: translateX(-120%);
	animation: login-shine 3.6s ease-in-out infinite;
}

.login-submit__text {
	position: relative;
	z-index: 1;
}

.login-card__tip {
	margin: 18px 0 0;
	text-align: center;
	font-size: 12px;
	color: rgba(148, 163, 184, 0.85);
}

@keyframes login-enter {
	from {
		opacity: 0;
		transform: translateY(16px);
	}
	to {
		opacity: 1;
		transform: translateY(0);
	}
}

@keyframes login-float {
	0%,
	100% {
		transform: translate3d(0, 0, 0);
	}
	50% {
		transform: translate3d(24px, -18px, 0);
	}
}

@keyframes login-spin {
	from {
		transform: rotate(0deg);
	}
	to {
		transform: rotate(360deg);
	}
}

@keyframes login-shine {
	0%,
	55% {
		transform: translateX(-120%);
	}
	80%,
	100% {
		transform: translateX(120%);
	}
}

@media (max-width: 860px) {
	.login-shell {
		grid-template-columns: 1fr;
		max-width: 440px;
	}

	.login-brand {
		padding: 0 4px;
		text-align: left;
	}

	.login-brand__points {
		display: none;
	}

	.login-brand__title {
		font-size: 36px;
	}
}

@media (max-width: 480px) {
	.login-page {
		padding: 18px 14px;
	}

	.login-card {
		padding: 28px 18px 22px;
		border-radius: 18px;
	}
}
</style>
