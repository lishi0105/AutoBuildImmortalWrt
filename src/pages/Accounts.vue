<!-- src/pages/Accounts.vue -->
<template>
  <div>
    <h2 style="margin:8px 0 16px;">账户管理</h2>

    <div class="toolbar">
      <el-input v-model="keyword" placeholder="搜索用户名" clearable @clear="onSearch" @keyup.enter.native="onSearch" style="width:240px"/>
      <div class="spacer"/>
      <el-button type="primary" @click="openCreate">+ 新增账户</el-button>
    </div>

    <el-table :data="rows" stripe>
      <el-table-column type="index" label="序号" width="80"/>
      <el-table-column prop="Username" label="用户名" min-width="160"/>
      <el-table-column prop="Role" label="角色" width="120">
        <template #default="{row}">
          {{ getRoleText(row.Role) }}
        </template>
      </el-table-column>
      <el-table-column prop="Status" label="状态" width="120">
        <template #default="{row}">
          <el-tag :type="row.Status===0?'success':'info'">{{ getStatusText(row.Status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="280">
        <template #default="{row}">
          <el-button link @click="openEdit(row)">编辑</el-button>
          <el-button 
            v-if="canResetPassword(row)" 
            link 
            type="warning" 
            @click="openReset(row)"
          >重置密码</el-button>
          <el-button link type="danger" @click="onDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager">
      <el-pagination
        background
        layout="prev, pager, next, jumper, ->, total"
        :current-page="page"
        :page-size="pageSize"
        :total="total"
        @current-change="(p:number)=>{page=p;fetchList()}"
      />
    </div>

    <!-- 新增/编辑 -->
    <el-dialog v-model="dialogVisible" :title="dialogMode==='create'?'新增账户':'编辑账户'" width="460px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="用户名">
          <el-input v-model="form.Username" :disabled="dialogMode==='edit'"/>
        </el-form-item>
        <el-form-item v-if="dialogMode==='create'" label="初始密码">
          <el-input v-model="form.password" type="password" show-password placeholder="至少8位"/>
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="form.Role" style="width: 200px">
            <el-option label="管理员" :value="0"/>
            <el-option label="普通用户" :value="1"/>
          </el-select>
        </el-form-item>
        <el-form-item v-if="dialogMode==='edit'" label="状态">
          <el-select v-model="form.Status" style="width: 200px">
            <el-option label="启用" :value="0"/>
            <el-option label="停用" :value="1"/>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible=false">取消</el-button>
        <el-button type="primary" @click="onSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 重置密码 -->
    <el-dialog v-model="resetVisible" title="修改密码" width="420px">
      <el-form :model="resetForm" label-width="100px">
        <el-form-item label="新密码">
          <el-input v-model="resetForm.password" type="password" show-password placeholder="至少8位"/>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="resetVisible=false">取消</el-button>
        <el-button type="primary" @click="onDoReset">重置</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { AccountAPI } from '@/api/acl'
import { ElMessageBox } from 'element-plus'

interface Row { ID:string; Username:string; Role:number; Status:number }

const rows = ref<Row[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(15)
const keyword = ref('')

// 当前登录用户信息（从 localStorage 或 store 获取）
const currentUser = ref<{ID:string; Role:number} | null>(null)

const dialogVisible = ref(false)
const dialogMode = ref<'create'|'edit'>('create')
const form = ref<Partial<Row & {password?:string}>>({ Role:1, Status:0 })

const resetVisible = ref(false)
const resetForm = ref<{ id?:string; password:string }>({ password:'' })

// 角色文本转换
const getRoleText = (role: number) => {
  return role === 0 ? '管理员' : '普通用户'
}

// 状态文本转换
const getStatusText = (status: number) => {
  return status === 0 ? '启用' : '停用'
}

// 判断是否可以重置密码
const canResetPassword = (row: Row) => {
  if (!currentUser.value) return false
  // 管理员可以重置所有用户密码
  if (currentUser.value.Role === 0) return true
  // 普通用户只能重置自己的密码
  return currentUser.value.ID === row.ID
}

// 获取当前用户信息
const loadCurrentUser = () => {
  // 从 localStorage 获取用户信息
  const userStr = localStorage.getItem('user')
  if (userStr) {
    try {
      currentUser.value = JSON.parse(userStr)
    } catch (e) {
      console.error('Failed to parse user info:', e)
    }
  }
}

const fetchList = async () => {
  const { data } = await AccountAPI.list({ keyword: keyword.value, page: page.value, page_size: pageSize.value })
  rows.value = data.items || []
  total.value = data.total || 0
}
const onSearch = () => { page.value = 1; fetchList() }

const openCreate = () => {
  dialogMode.value = 'create'
  form.value = { Username:'', password:'', Role:1, Status:0 }
  dialogVisible.value = true
}
const openEdit = (row: Row) => {
  dialogMode.value = 'edit'
  form.value = { ID:row.ID, Username:row.Username, Role:row.Role, Status:row.Status }
  dialogVisible.value = true
}
const onSubmit = async () => {
  if (dialogMode.value === 'create') {
    if (!form.value.Username || !form.value.password) return
    await AccountAPI.create({ 
      Username: form.value.Username!, 
      Password: form.value.password!, 
      Role: form.value.Role ?? 1 
    })
  } else {
    await AccountAPI.update({ 
      ID: form.value.ID!, 
      Username: form.value.Username!, 
      Role: form.value.Role!, 
      Status: form.value.Status! 
    })
  }
  dialogVisible.value = false
  fetchList()
}

const openReset = (row: Row) => {
  resetForm.value = { id: row.ID, password: '' }
  resetVisible.value = true
}
const onDoReset = async () => {
  if (!resetForm.value.password) return
  await AccountAPI.resetPassword({ ID: resetForm.value.id!, Password: resetForm.value.password })
  resetVisible.value = false
}

const onDelete = async (row: Row) => {
  try {
    await ElMessageBox.confirm(`确认删除账户 "${row.Username}" ?`, '提示', { type: 'warning' })
    await AccountAPI.remove(row.ID)
    fetchList()
  } catch {}
}

onMounted(() => {
  loadCurrentUser()
  fetchList()
})
</script>

<style scoped>
.toolbar { display:flex; gap:12px; align-items:center; margin-bottom:12px; }
.spacer { flex:1; }
.pager { display:flex; justify-content:flex-end; padding-top:12px; }
</style>
