<template>
    <div class="dialogBox">
        <el-dialog
            :title="prop_data.title"
            :visible.sync="visable"
            width="500px"
            center
            @open="handleOpen"
        >
            <el-form label-width="90px" :inline="true">

                <!-- 父角色 -->
                <el-form-item
                    v-if="parent"
                    label="父角色:"
                    style="margin-left: 30px"
                >
                    <el-input
                        v-model="parent"
                        style="width:250px"
                        :disabled="true"
                    ></el-input>
                </el-form-item>

                <!-- 角色名 -->
                <el-form-item
                    label="角色名:"
                    style="margin-left: 30px"
                >
                    <el-input
                        v-model="data.role_name"
                        style="width:250px"
                        :disabled="isReadonly"
                    ></el-input>
                </el-form-item>

                <!-- 所属商户 -->
                <el-form-item
                    label="所属商户"
                    prop="merchant_id"
                    style="margin-left: 30px"
					 v-if="!IsMerchant()"
                >
                    <el-select
                        v-model="data.merchant_id"
                        style="width:250px"
                        clearable
                        :disabled="true"
                    >
                        <el-option
                            v-for="(item, idx) in merchantsOptions"
                            :key="idx"
                            :label="item.value"
                            :value="Number(item.key)"
                        />
                    </el-select>
                </el-form-item>

                <!-- 状态 -->
                <el-form-item
                    label="状态:"
                    style="margin-left: 30px"
                >
                    <el-select
                        v-model="data.state"
                        style="width:250px"
                        :disabled="isReadonly"
                    >
                        <el-option
                            v-for="item in options.state_disableenable"
                            :key="item.key"
                            :label="item.value"
                            :value="Number(item.key)"
                        ></el-option>
                    </el-select>
                </el-form-item>

                <!-- 备注 -->
                <el-form-item
                    label="备注:"
                    style="margin-left: 30px"
                >
                    <el-input
                        type="textarea"
                        v-model="data.memo"
                        :rows="4"
                        style="width:250px"
                    ></el-input>
                </el-form-item>

                <!-- 权限 -->
                <el-form-item
                    label="权限:"
                    style="margin-left: 30px"
                    v-show="tree_show"
                >
                    <el-tree
                        style="
                            margin-left: 85px;
                            margin-top: -30px;
                            width: 250px
                        "
                        ref="authtree"
                        :default-checked-keys="tree_selected"
                        :default-expanded-keys="default_expand"
                        node-key="path"
                        :props="tree_data"
                        show-checkbox
                    >
                    </el-tree>
                </el-form-item>
            </el-form>

            <span slot="footer" class="dialog-footer">
                <el-button
                    v-if="isReadonly"
                    @click="visable = false"
                >
                    关闭
                </el-button>

                <el-button
                    v-else
                    type="primary"
                    @click="handleCommit"
                >
                    确定
                </el-button>
            </span>
        </el-dialog>
    </div>
</template>

<script>
import dlgbase from '@/script/dlgbase'
import { sortAuthTreeByRouter } from '@/script/permission'
import { getRouters } from '@/script/router'
import { mapGetters } from 'vuex'

export default {
    extends: dlgbase,

    data() {
        return {
            roles: [],

            tree_show: false,

            tree_data: {
                label: 'label',
                children: 'children',
                disabled: 'disabled',
            },

            default_expand: [],
            tree_selected: [],

            merchantsOptions: [],

            parentroledata: null,
            roledata: null,

            parent: null,
            targetRoleName: '',
            parentRoleItem: null,
            currentRoleItem: null,

            data: {
                id: null,
                role_name: '',
                memo: '',
                parent: '',
                parent_id: null,
                merchant_id: null,
                state: 1,
            },
        }
    },

    computed: {
        ...mapGetters([
            'options',
            'userinfo'
        ]),

        myRoleName() {
            const u = this.userinfo || {}
            return (
                u.role_name ||
                u.RoleName ||
                u.role ||
                ''
            )
        },

        isReadonly() {
            // if (this.prop_data.readonly) {
            //     return true
            // }
            // if (!this.prop_data.edit) {
            //     return false
            // }
            // const targetRole = this.data.role_name
            // if (!targetRole || !this.myRoleName) {
            //     return false
            // }
            // if (`${targetRole}` === `${this.myRoleName}`) {
            //     return true
            // }
            return false
        },

        isViewSelf() {
            if (!this.myRoleName || !this.isReadonly) {
                return false
            }
            return this.isViewSelfRole()
        },
    },

    methods: {

        isViewSelfRole() {
            const name =
                this.targetRoleName ||
                this.data.role_name ||
                ''
            return (
                !!this.myRoleName &&
                `${name}` === `${this.myRoleName}`
            )
        },

        onOpen() {
            const item = this.prop_data.item || {}
            this.currentRoleItem = item
            this.parentRoleItem = this.prop_data.parent || null

            Object.assign(
                this.data,
                this.init_data || {},
                item
            )

            // 新增子角色
            if (this.prop_data.add) {
                const parentItem = this.prop_data.parent || {}
                this.data.merchant_id =
                    parentItem.merchant_id != null
                        ? Number(parentItem.merchant_id)
                        : null
            }
            // 编辑
            if (this.prop_data.edit) {
                this.data.merchant_id =
                    item.merchant_id != null
                        ? Number(item.merchant_id)
                        : null
            }

            // 父角色处理
            if (this.prop_data.edit) {
                const parentItem = this.prop_data.parent || null
                this.parent =
                    item.parent ||
                    item.Parent ||
                    this.data.parent ||
                    (parentItem
                        ? (
                            parentItem.role_name ||
                            parentItem.RoleName ||
                            ''
                        )
                        : '')
                this.data.parent_id =
                    item.parent_id != null
                        ? Number(item.parent_id)
                        : (
                            parentItem &&
                            parentItem.id != null
                                ? Number(parentItem.id)
                                : null
                        )
                if (this.prop_data.readonly) {
                    if (
                        `${item.role_name}` ===
                        `${this.myRoleName}`
                    ) {
                        this.targetRoleName = this.myRoleName
                        this.data.role_name = this.myRoleName
                    } else {
                        this.targetRoleName = item.role_name || ''
                        this.data.role_name = this.targetRoleName
                    }
                } else {
                    this.targetRoleName = item.role_name || ''
                    this.data.role_name = this.targetRoleName
                }
            } else {
                this.targetRoleName = ''
                const parentItem = this.prop_data.parent || {}
                this.parent =
                    parentItem.role_name ||
                    parentItem.RoleName ||
                    ''
                this.data.parent_id =
                    parentItem.id != null
                        ? Number(parentItem.id)
                        : null
                this.data.role_name = ''
            }

            this.initMerchantsOptions()

            // 权限树相关
            this.tree_show = false
            // this.roles = []
            this.parentroledata = null
            this.roledata = null
            this.default_expand = []
            this.tree_selected = []

            // this.getRoles()
            this.showAuthTree()
        },

        initMerchantsOptions() {
            const merchants =
                Array.isArray(this.options.merchants)
                    ? this.options.merchants
                    : []
            const list = merchants.map(item => ({
                key: Number(item.key),
                value: item.value,
            }))
            const hasTotalBackend =
                list.some(
                    item => Number(item.key) === 1
                )
            if (!hasTotalBackend) {
                list.unshift({
                    key: 1,
                    value: '总后台',
                })
            }
            this.merchantsOptions = list
        },

        commitData(next) {
            if (this.isReadonly) {
                return
            }
            // 获取权限树
            let selected = []
            if (this.$refs.authtree) {
                selected = this.$refs.authtree.getCheckedNodes()
            }
            let tree = this.removeEmptyChildren(this.buildTree(selected))

            // 新增角色
            if (this.prop_data.add) {
                const parentItem =
                    this.parentRoleItem ||
                    this.prop_data.parent ||
                    {}
                const parentId =
                    parentItem.id != null
                        ? Number(parentItem.id)
                        : null
                if (
                    parentId === null ||
                    Number.isNaN(parentId)
                ) {
                    return this.$message.error(
                        '未获取到父角色ID，无法创建子角色'
                    )
                }
                const data = {
                    parent: this.parent,
                    parent_id: parentId,
                    role_name: this.data.role_name,
                    role_data: JSON.stringify(tree),
                    memo: this.data.memo,
                    state: this.data.state,
                    merchant_id:
                        this.data.merchant_id != null
                            ? Number(this.data.merchant_id)
                            : null,
                }
                this.$post(
                    '/v1/AdminRoleCreate',
                    data
                ).then(() => {
                    this.$message.success(
                        '添加成功'
                    )
                    next(true)
                })
                return
            }

            // 编辑角色
            if (this.prop_data.edit) {
                const data = {
                    id: this.data.id,
                    role_name:
                        this.targetRoleName ||
                        this.data.role_name,
                    role_data: JSON.stringify(tree),
                    memo: this.data.memo,
                    state: this.data.state,
                    merchant_id:
                        this.data.merchant_id != null
                            ? Number(this.data.merchant_id)
                            : null,
                }
                this.$post(
                    '/v1/AdminRoleUpdate',
                    data
                ).then(() => {
                    this.$message.success(
                        '编辑成功'
                    )
                    next(true)
                })
            }
        },

        // getRoles() {
        //     setTimeout(() => {
        //         this.$post(
        //             '/v1/AdminRoleOptions',
        //             {},
        //             {
        //                 noloading: true
        //             }
        //         ).then((result) => {
        //             this.roles = result.data || []
        //         })
        //     }, 100)
        // },

        getCurrentRoleName() {
            return (
                this.targetRoleName ||
                this.data.role_name ||
                ''
            )
        },

        findRoleByName(list, roleName) {
            if (!Array.isArray(list)) {
                return null
            }
            if (!roleName) {
                return null
            }
            return (
                list.find(item => {
                    return (
                        `${item.role_name || ''}` ===
                        `${roleName}`
                    )
                }) || null
            )
        },

        // 原fetchRoleByName已废弃不用，见showAuthTree中实现

        // 商户根角色编辑上限：来自 Options.merchant_full_auth，不含总后台「商户管理」。
        getMerchantFullAuth() {
            const raw =
                (this.options && this.options.merchant_full_auth) ||
                ''
            if (Array.isArray(raw)) {
                return JSON.parse(JSON.stringify(raw))
            }
            if (typeof raw === 'string' && raw) {
                try {
                    const data = JSON.parse(raw)
                    return Array.isArray(data) ? data : []
                } catch (e) {
                    console.error('解析 merchant_full_auth 失败:', e)
                    return []
                }
            }
            return []
        },

        parseRoleData(role) {
            if (!role) {
                return []
            }
            if (!role.role_data) {
                return []
            }
            if (Array.isArray(role.role_data)) {
                return JSON.parse(
                    JSON.stringify(role.role_data)
                )
            }
            try {
                const data =
                    JSON.parse(role.role_data)
                return Array.isArray(data)
                    ? data
                    : []
            } catch (e) {
                console.error(
                    '解析 role_data 失败:',
                    e
                )
                return []
            }
        },

        /**
         * 编辑无父角色时：商户根用 merchant_full_auth；总后台根用 AdminUserAuth。
         */
        showAuthTree() {
            this.tree_show = false

            // 新增
            if (this.prop_data.add) {
                const parentName = this.parent || ''
                if (!parentName) {
                    this.parentroledata = []
                    this.roledata = []
                    this.renderAuthTree([], [])
                    return
                }
                this.$post(
                    '/v1/AdminRoleList',
                    {
                        role_id: this.prop_data.parent?.id
                    },
                    {
                        noloading: true
                    }
                ).then((result) => {
                    const list = result.data || []
                    const matchedRole = this.findRoleByName(list, parentName)
                    if (!matchedRole) {
                        console.warn(
                            'AdminRoleList 未匹配到父角色:',
                            parentName
                        )
                        this.parentroledata = []
                        this.roledata = []
                        this.renderAuthTree([], [])
                        return
                    }
                    const parentRoleData = this.parseRoleData(matchedRole)
                    this.parentroledata = parentRoleData
                    this.roledata = []
                    this.parentRoleItem = matchedRole
                    if (matchedRole.merchant_id != null) {
                        this.data.merchant_id =
                            Number(matchedRole.merchant_id)
                    }
                    if (matchedRole.id != null) {
                        this.data.parent_id = Number(matchedRole.id)
                    }
                    this.renderAuthTree(parentRoleData, [])
                }).catch((error) => {
                    console.error('获取父角色权限失败:', error)
                    this.parentroledata = []
                    this.roledata = []
                    this.renderAuthTree([], [])
                })
                return
            }

            // 查看自己
            if (
                this.prop_data.readonly &&
                this.isViewSelfRole()
            ) {
                const roleName = this.myRoleName
                this.$post(
                    '/v1/AdminRoleList',
                    {
                        role_id: this.data.parent_id,	
                    },
                    {
                        noloading: true
                    }
                ).then((result) => {
                    const list = result.data || []
                    const matchedRole = this.findRoleByName(list, roleName)
                    if (!matchedRole) {
                        this.roledata = []
                        this.parentroledata = []
                        this.renderAuthTree([], [])
                        return
                    }
                    this.roledata = this.parseRoleData(matchedRole)
                    this.parentroledata = []
                    this.renderAuthTree(this.roledata, this.roledata)
                }).catch((error) => {
                    console.error(
                        '获取当前角色权限失败:',
                        error
                    )
                    this.roledata = []
                    this.parentroledata = []
                    this.renderAuthTree([], [])
                })
                return
            }

            // 编辑角色
            if (this.prop_data.edit) {
                const roleName = this.getCurrentRoleName()
                const parentName = this.parent || ''
                if (!roleName) {
                    this.parentroledata = []
                    this.roledata = []
                    this.renderAuthTree([], [])
                    return
                }

                let parentRoleId = this.data.parent_id
                let currentRoleId = this.data.id
                const editingMerchantId = Number(
                    this.data.merchant_id ||
                    (this.prop_data.item && this.prop_data.item.merchant_id) ||
                    0
                )

                // 无父角色：商户根角色用商户全量树封顶；总后台才用当前登录人 AdminUserAuth。
                if (!parentName || !parentRoleId) {
                    const applyRootCeiling = (parentRoleData) => {
                        if (currentRoleId) {
                            this.$post(
                                '/v1/AdminRoleList',
                                { role_id: currentRoleId },
                                { noloading: true }
                            ).then(currentResult => {
                                const list = currentResult.data || []
                                const currentRole = this.findRoleByName(list, roleName)
                                if (!currentRole) {
                                    console.warn(
                                        'AdminRoleList 未匹配到当前角色:',
                                        roleName
                                    )
                                    this.parentroledata = []
                                    this.roledata = []
                                    this.renderAuthTree([], [])
                                    return
                                }
                                this.currentRoleItem = currentRole
                                if (currentRole.merchant_id != null) {
                                    this.data.merchant_id = Number(currentRole.merchant_id)
                                }
                                if (currentRole.parent_id != null) {
                                    this.data.parent_id = Number(currentRole.parent_id)
                                }
                                if (currentRole.parent != null) {
                                    this.parent = currentRole.parent
                                }
                                const currentRoleData = this.parseRoleData(currentRole)
                                this.roledata = currentRoleData
                                this.parentroledata = parentRoleData
                                this.renderAuthTree(parentRoleData, currentRoleData)
                            }).catch(err => {
                                console.error('获取当前角色权限失败:', err)
                                this.parentroledata = parentRoleData
                                this.roledata = []
                                this.renderAuthTree(parentRoleData, [])
                            })
                            return
                        }
                        this.parentroledata = parentRoleData
                        this.roledata = []
                        this.renderAuthTree(parentRoleData, [])
                    }

                    if (editingMerchantId && editingMerchantId !== 1) {
                        applyRootCeiling(this.getMerchantFullAuth())
                        return
                    }

                    this.$post(
                        '/v1/AdminUserAuth',
                        {},
                        { noloading: true }
                    )
                    .then(fullAuthResult => {
                        let parentRoleData = []
                        if (Array.isArray(fullAuthResult.role_data)) {
                            parentRoleData = fullAuthResult.role_data
                        } else if (typeof fullAuthResult.role_data === 'string') {
                            try {
                                parentRoleData = JSON.parse(fullAuthResult.role_data) || []
                            } catch (e) {
                                parentRoleData = []
                            }
                        }
                        applyRootCeiling(parentRoleData)
                    })
                    .catch(err => {
                        console.error('获取全权限失败:', err)
                        this.parentroledata = []
                        this.roledata = []
                        this.renderAuthTree([], [])
                    })
                    return
                }

                // 有父角色（原逻辑）
                let parentRolePromise = parentName && parentRoleId
                    ? this.$post(
                        '/v1/AdminRoleList',
                        { role_id: parentRoleId },
                        { noloading: true }
                    ).then(result => {
                        const list = result.data || []
                        return this.findRoleByName(list, parentName)
                    })
                    : Promise.resolve(null)

                let currentRolePromise =
                    currentRoleId
                        ? this.$post(
                            '/v1/AdminRoleList',
                            { role_id: currentRoleId },
                            { noloading: true }
                        ).then(result => {
                            const list = result.data || []
                            return this.findRoleByName(list, roleName)
                        })
                        : Promise.resolve(null)

                Promise.all([parentRolePromise, currentRolePromise])
                    .then(([parentRole, currentRole]) => {
                        if (!currentRole) {
                            console.warn(
                                'AdminRoleList 未匹配到当前角色:',
                                roleName
                            )
                            this.parentroledata = []
                            this.roledata = []
                            this.renderAuthTree([], [])
                            return
                        }
                        this.currentRoleItem = currentRole
                        if (currentRole.merchant_id != null) {
                            this.data.merchant_id = Number(currentRole.merchant_id)
                        }
                        if (currentRole.parent_id != null) {
                            this.data.parent_id = Number(currentRole.parent_id)
                        }
                        if (currentRole.parent != null) {
                            this.parent = currentRole.parent
                        }
                        const currentRoleData = this.parseRoleData(currentRole)
                        this.roledata = currentRoleData
                        let parentRoleData = []
                        if (parentRole) {
                            this.parentRoleItem = parentRole
                            parentRoleData = this.parseRoleData(parentRole)
                        } else if (parentName) {
                            console.warn(
                                'AdminRoleList 未匹配到父角色:',
                                parentName
                            )
                        }
                        if (!parentRoleData.length) {
                            parentRoleData = currentRoleData
                        }
                        this.parentroledata = parentRoleData
                        this.renderAuthTree(parentRoleData, currentRoleData)
                    })
                    .catch(error => {
                        console.error(
                            '获取角色权限失败:',
                            error
                        )
                        this.parentroledata = []
                        this.roledata = []
                        this.renderAuthTree([], [])
                    })
                return
            }
        },

        renderAuthTree(authData, selectedData) {
            this.parentroledata =
                Array.isArray(authData)
                    ? authData
                    : []
            this.roledata =
                Array.isArray(selectedData)
                    ? selectedData
                    : []
            const treedata = this.getTreeData()
            this.tree_selected = treedata.selected
            this.default_expand = treedata.default_expand
            this.$nextTick(() => {
                if (
                    this.$refs.authtree &&
                    this.$refs.authtree.root
                ) {
                    this.$refs.authtree.root.setData(
                        treedata.menu
                    )
                }
                this.$nextTick(() => {
                    if (!this.$refs.authtree) {
                        return
                    }
                    if (
                        Array.isArray(this.tree_selected)
                    ) {
                        this.tree_selected.forEach(
                            key => {
                                this.$refs.authtree.setChecked(
                                    key,
                                    true,
                                    false
                                )
                            }
                        )
                    }
                    this.tree_show = true
                })
            })
        },

        getTreeData() {
            this.default_expand = []
            const routerOrder = getRouters()
            let menu = []
            if (this.isViewSelf) {
                const checkedTree =
                    sortAuthTreeByRouter(
                        this.filterCheckedAuthTree(
                            JSON.parse(
                                JSON.stringify(
                                    this.roledata || []
                                )
                            )
                        ),
                        routerOrder
                    )
                menu = this.formatAuthTree(checkedTree)
                for (const item of checkedTree) {
                    this.default_expand.push(item.path)
                }
            } else {
                const fullAuth =
                    sortAuthTreeByRouter(
                        JSON.parse(
                            JSON.stringify(
                                this.parentroledata || []
                            )
                        ),
                        routerOrder
                    )
                menu = this.formatAuthTree(fullAuth)
                for (const item of fullAuth) {
                    this.default_expand.push(item.path)
                }
            }
            let selected = []
            if (Array.isArray(this.roledata)) {
                selected = this.flattenAuth(this.roledata)
            }
            return {
                menu,
                selected,
                default_expand: this.default_expand
            }
        },

        filterCheckedAuthTree(data) {
            if (!Array.isArray(data)) {
                return []
            }
            return data.reduce(
                (acc, item) => {
                    const children =
                        Array.isArray(
                            item.children
                        )
                            ? this.filterCheckedAuthTree(
                                item.children
                            )
                            : []
                    if (
                        Number(item.auth) === 1 ||
                        children.length > 0
                    ) {
                        const node = {
                            name: item.name
                        }
                        if (children.length > 0) {
                            node.children = children
                        }
                        acc.push(node)
                    }
                    return acc
                },
                []
            )
        },

        formatAuthTree(
            data,
            path = []
        ) {
            if (!Array.isArray(data)) {
                return []
            }
            for (const item of data) {
                const currentPath = [
                    ...path,
                    item.name
                ]
                item.label = item.name
                item.path = currentPath.join('.')
                item.disabled = this.isReadonly
                if (
                    Array.isArray(
                        item.children
                    )
                ) {
                    this.formatAuthTree(
                        item.children,
                        currentPath
                    )
                }
            }
            return data
        },

        flattenAuth(
            data,
            path = [],
            result = []
        ) {
            if (!Array.isArray(data)) {
                return result
            }
            data.forEach(item => {
                const currentPath = [
                    ...path,
                    item.name
                ]
                if (
                    Number(item.auth) === 1
                ) {
                    result.push(
                        currentPath.join('.')
                    )
                }
                if (
                    Array.isArray(
                        item.children
                    )
                ) {
                    this.flattenAuth(
                        item.children,
                        currentPath,
                        result
                    )
                }
            })
            return result
        },

        buildTree(list) {
            const root = []
            if (!Array.isArray(list)) {
                return root
            }
            for (const item of list) {
                if (!item.auth) {
                    continue
                }
                if (!item.path) {
                    continue
                }
                const paths =
                    item.path.split('.')
                let current = root
                for (
                    let i = 0;
                    i < paths.length;
                    i++
                ) {
                    const name =
                        paths[i]
                    let node =
                        current.find(
                            v =>
                                v.name === name
                        )
                    if (!node) {
                        node = {
                            name
                        }
                        current.push(node)
                    }
                    if (
                        i ===
                        paths.length - 1
                    ) {
                        node.auth = 1
                    } else {
                        if (!node.children) {
                            node.children = []
                        }
                        current =
                            node.children
                    }
                }
            }
            return root
        },

        removeEmptyChildren(nodes) {
            if (!Array.isArray(nodes)) {
                return nodes
            }
            for (const node of nodes) {
                if (
                    node.children &&
                    node.children.length
                ) {
                    this.removeEmptyChildren(
                        node.children
                    )
                } else {
                    delete node.children
                }
            }
            return nodes
        }
    },
}
</script>