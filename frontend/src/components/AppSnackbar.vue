<script setup lang="ts">
import { useSnackbar } from '@/composables/useSnackbar'

const { queue } = useSnackbar()
</script>

<template>
  <v-snackbar-queue v-model="queue" timeout="4000" closable />
</template>
