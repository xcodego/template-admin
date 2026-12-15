<template>
	<el-dialog
		title="登录谷歌秘钥"
		:visible.sync="dialogVisible"
		width="420px"
		center
		:close-on-click-modal="false"
		:close-on-press-escape="false"
		:show-close="false"
		class="google-auth-secret-dialog"
	>
		<div class="google-auth-body">
			<div v-if="merchantCreate" class="merchant-admin-box">
				<div class="merchant-admin-info">
					<div class="info-line">
						<span class="info-label">商户超管账号</span>
						<span class="info-colon">: </span>
						<span class="info-value">{{ displayAdminAccount }}</span>
					</div>
					<div class="info-line">
						<span class="info-label">密码</span>
						<span class="info-colon">: </span>
						<span class="info-value">{{ displayAdminPassword }}</span>
					</div>
				</div>
				<el-button type="text" class="copy-btn merchant-admin-copy" @click="copyMerchantAdmin">复制</el-button>
			</div>
			<div class="qr-wrapper">
				<vue-qr v-if="qrCode" :text="qrCode" :size="200" />
			</div>
			<div class="secret-row">
				<span class="secret-text">{{ secret || '--' }}</span>
				<el-button type="text" class="copy-btn" @click="copySecret">复制</el-button>
			</div>
			<div class="warning-box">
				<template v-if="merchantCreate">
					<p class="warning-title">⚠ 警告，请务必保存本谷歌秘钥和该商户超管账号</p>
					<p class="warning-desc">关闭窗口后将无法再查看本秘钥和商户超管账号</p>
				</template>
				<template v-else>
					<p class="warning-title">⚠ 警告，请务必保存本谷歌秘钥</p>
					<p class="warning-desc">关闭窗口后将无法再查看本秘钥</p>
				</template>
			</div>
		</div>
		<div slot="footer" class="dialog-footer-center">
			<el-button type="primary" @click="handleClose">我已保存，关闭窗口</el-button>
		</div>
	</el-dialog>
</template>

<script>
import VueQr from 'vue-qr'

export default {
	name: 'GoogleAuthSecretDialog',
	components: { VueQr },
	props: {
		show: {
			type: Boolean,
			default: false,
		},
		qrCode: {
			type: String,
			default: '',
		},
		secret: {
			type: String,
			default: '',
		},
		merchantId: {
			type: [String, Number],
			default: '',
		},
		merchantAdminAccount: {
			type: String,
			default: '',
		},
		merchantAdminPassword: {
			type: String,
			default: '',
		},
		merchantCreate: {
			type: Boolean,
			default: false,
		},
	},
	computed: {
		dialogVisible: {
			get() {
				return this.show
			},
			set(val) {
				this.$emit('update:show', val)
			},
		},
		// 优先用创建时填写的账号；未传时兼容旧的 admin_${merchantId} 约定。
		displayAdminAccount() {
			if (this.merchantAdminAccount) return this.merchantAdminAccount
			if (this.merchantId === '' || this.merchantId == null) return ''
			return `admin_${this.merchantId}`
		},
		displayAdminPassword() {
			if (this.merchantAdminPassword) return this.merchantAdminPassword
			return this.displayAdminAccount
		},
	},
	methods: {
		copyToClipboard(text) {
			const textarea = document.createElement('textarea')
			textarea.value = `${text}`
			document.body.appendChild(textarea)
			textarea.select()
			document.execCommand('copy')
			document.body.removeChild(textarea)
			this.$message.success('复制成功')
		},
		copyMerchantAdmin() {
			if (!this.displayAdminAccount) {
				this.$message.error('复制失败，无数据')
				return
			}
			const text = [
				`商户超管账号: ${this.displayAdminAccount}`,
				`密码: ${this.displayAdminPassword}`,
			].join('\n')
			this.copyToClipboard(text)
		},
		copySecret() {
			if (!this.secret) {
				this.$message.error('复制失败，无数据')
				return
			}
			this.copyToClipboard(this.secret)
		},
		handleClose() {
			this.dialogVisible = false
			this.$emit('saved')
		},
	},
}
</script>

<style scoped>
.google-auth-body {
	text-align: center;
}

.merchant-admin-box {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 12px;
	margin-bottom: 16px;
}

.merchant-admin-info {
	text-align: left;
}

.info-line {
	font-size: 14px;
	color: #303133;
	line-height: 1.6;
	word-break: break-all;
	display: flex;
	align-items: flex-start;
}

.info-label {
	width: 98px;
	flex-shrink: 0;
	text-align: right;
	white-space: nowrap;
}

.info-colon {
	width: 14px;
	flex-shrink: 0;
	text-align: center;
}

.info-value {
	flex: 1;
	word-break: break-all;
}

.merchant-admin-copy {
	flex-shrink: 0;
	align-self: center;
}

.qr-wrapper {
	display: flex;
	justify-content: center;
	margin-bottom: 16px;
}

.secret-row {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 8px;
	margin-bottom: 20px;
}

.secret-text {
	font-size: 14px;
	color: #303133;
	word-break: break-all;
}

.copy-btn {
	padding: 0;
}

.warning-box {
	text-align: center;
}

.warning-title {
	margin: 0 0 8px;
	font-size: 14px;
	font-weight: 600;
	color: #f56c6c;
}

.warning-desc {
	margin: 0;
	font-size: 13px;
	color: #f56c6c;
}

.dialog-footer-center {
	text-align: center;
}
</style>
