<template>
	<div>
		<div class="navbar">
			<hamburger id="hamburger-container" :is-active="sidebar.opened" class="hamburger-container"
				@toggleClick="toggleSideBar" />
			<breadcrumb id="breadcrumb-container" class="breadcrumb-container" />
			<div class="right-menu">
				<el-dropdown class="avatar-container right-menu-item hover-effect" trigger="click">
					<div class="avatar-wrapper">
						<span>{{ userinfo.account }}</span>
					</div>
					<el-dropdown-menu slot="dropdown">
						<el-dropdown-item divided @click.native="goHome">
							<span style="display: block">个人信息</span>
						</el-dropdown-item>
						<el-dropdown-item divided @click.native="alter_password">
							<span style="display: block">修改登录密码</span>
						</el-dropdown-item>
						<el-dropdown-item divided @click.native="alter_verify_secret">
							<span style="display: block">修改验证码秘钥</span>
						</el-dropdown-item>
						<el-dropdown-item divided @click.native="logout">
							<span style="display: block" class="red">退出登录</span>
						</el-dropdown-item>
					</el-dropdown-menu>
				</el-dropdown>
			</div>
		</div>
		<el-dialog title="修改密码" center :visible.sync="alter_dialog" width="400px" @close="alter_dialog = false"
			:modal="false">
			<el-form :inline="true" style="margin-left: 40px">
				<el-form-item label="旧密码:">
					<el-input v-model="old_password" show-password></el-input>
				</el-form-item>
				<el-form-item label="新密码:">
					<el-input v-model="new_password" show-password></el-input>
				</el-form-item>
			</el-form>
			<span slot="footer" class="dialog-footer">
				<el-button type="primary" @click="change_password">确定</el-button>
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
import { mapGetters } from 'vuex'
import breadcrumb from './breadcrumb'
import hamburger from './hamburger'
import GoogleAuthSecretDialog from '@/components/GoogleAuthSecretDialog.vue'
export default {
	components: {
		breadcrumb,
		hamburger,
		GoogleAuthSecretDialog,
	},
	computed: {
		...mapGetters(['sidebar', 'avatar', 'device', 'userinfo']),
	},
	data() {
		return {
			alter_dialog: false,
			old_password: '',
			new_password: '',
			googleAuthVisible: false,
			googleAuthData: {
				qr_code: '',
				secret: '',
			},
			needReloginAfterSecret: false,
		}
	},
	methods: {
		toggleSideBar() {
			this.$store.dispatch('app/toggleSideBar')
		},
		goHome() {
			this.$router.push({ path: '/home' })
		},
		async logout() {
			this.$post('/v1/AdminUserLogout', {}).then(() => {
				this.clearSessionAndGoLogin()
			}).catch(() => {
				this.clearSessionAndGoLogin()
			})
		},
		async alter_password() {
			this.old_password = ''
			this.new_password = ''
			this.alter_dialog = true
		},
		alter_verify_secret() {
			this.$post('/v1/AdminUserChangeVerifySecret', {}).then((result) => {
				this.googleAuthData = {
					qr_code: result.qr_code || '',
					secret: result.secret || '',
				}
				this.needReloginAfterSecret = true
				this.googleAuthVisible = true
			})
		},
		afterVerifySecretClosed() {
			if (!this.needReloginAfterSecret) return
			this.needReloginAfterSecret = false
			this.$message.success('秘钥已更新，请重新登录')
			this.clearSessionAndGoLogin()
		},
		change_password() {
			if (!this.old_password) {
				this.$message.error('旧密码不能为空')
				return
			}
			if (!this.new_password) {
				this.$message.error('新密码不能为空')
				return
			}
			if (this.old_password === this.new_password) {
				this.$message.error('新密码不能与旧密码相同')
				return
			}
			this.$post('/v1/AdminUserChangePassword', {
				old_password: this.old_password,
				new_password: this.new_password,
			}).then(() => {
				this.alter_dialog = false
				this.$message.success('密码修改成功，请重新登录')
				this.clearSessionAndGoLogin()
			})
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

<style lang="scss" scoped>
.v-modal {
	z-index: 0;
}

.navbar {
	height: 50px;
	overflow: hidden;
	position: relative;
	background: #fff;
	box-shadow: 0 1px 4px rgba(0, 21, 41, 0.08);

	.hamburger-container {
		line-height: 46px;
		height: 100%;
		float: left;
		cursor: pointer;
		transition: background 0.3s;
		-webkit-tap-highlight-color: transparent;

		&:hover {
			background: rgba(0, 0, 0, 0.025);
		}
	}

	.breadcrumb-container {
		float: left;
	}

	.errLog-container {
		display: inline-block;
		vertical-align: top;
	}

	.right-menu {
		float: right;
		height: 100%;
		line-height: 50px;

		&:focus {
			outline: none;
		}

		.right-menu-item {
			display: inline-block;
			padding: 0 8px;
			height: 100%;
			font-size: 18px;
			color: #5a5e66;
			vertical-align: text-bottom;

			&.hover-effect {
				cursor: pointer;
				transition: background 0.3s;

				&:hover {
					background: rgba(0, 0, 0, 0.025);
				}
			}
		}

		.avatar-container {
			margin-right: 30px;

			.avatar-wrapper {
				margin-top: 5px;
				position: relative;

				.user-avatar {
					cursor: pointer;
					width: 40px;
					height: 40px;
					border-radius: 10px;
				}

				.el-icon-caret-bottom {
					cursor: pointer;
					position: absolute;
					right: -20px;
					top: 25px;
					font-size: 12px;
				}
			}
		}
	}
}
</style>
