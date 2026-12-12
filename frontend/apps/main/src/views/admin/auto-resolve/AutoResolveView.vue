<template>
  <AdminSplitLayout>
    <template #content>
      <AutoResolveForm />
    </template>
    <template #help>
      <p>{{ $t('admin.autoResolve.help.description') }}</p>
      <p>{{ $t('admin.autoResolve.help.reopen') }}</p>
      <p>{{ $t('admin.autoResolve.help.automations') }}</p>
    </template>
  </AdminSplitLayout>
</template>

<script setup>
import AdminSplitLayout from '@/layouts/admin/AdminSplitLayout.vue'
import AutoResolveForm from '@main/features/admin/auto-resolve/AutoResolveForm.vue'
</script>
