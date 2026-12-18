import { ref } from 'vue'
import { api } from '@/api'
import type { Invite, Member } from '@/api'
import { defineController } from './defineController'

export const useMembersController = defineController(() => {
  const members = ref<Member[]>([])
  const invites = ref<Invite[]>([])

  async function load() {
    const [memberList, inviteList] = await Promise.all([api.members.getAll(), api.invites.getAll()])
    members.value = memberList
    invites.value = inviteList
  }

  /** Sends an invitation and returns the server's confirmation message. */
  async function sendInvite(email: string, role: string): Promise<string> {
    const message = await api.invites.create(email, role)
    invites.value = await api.invites.getAll()
    return message
  }

  async function revokeInvite(invite: Invite) {
    await api.invites.remove(invite.id)
    invites.value = invites.value.filter((i) => i.id !== invite.id)
  }

  /** Optimistic; on failure the list is reloaded and the error rethrown. */
  async function changeRole(member: Member, role: string) {
    try {
      await api.members.updateRole(member.id, role)
      member.role = role
    } catch (error) {
      members.value = await api.members.getAll()
      throw error
    }
  }

  async function remove(member: Member) {
    await api.members.remove(member.id)
    members.value = members.value.filter((m) => m.id !== member.id)
  }

  return { members, invites, load, sendInvite, revokeInvite, changeRole, remove }
})