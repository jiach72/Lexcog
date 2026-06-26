import { useAuthStore } from '@/stores/auth'
import { useChatResourcesStore } from '@/stores/chatResources'
import { useCommercialCapabilitiesStore } from '@/stores/commercialCapabilities'
import { useEditorResourcesStore } from '@/stores/editorResources'
import { useOrganizationStore } from '@/stores/organization'

export function resetClientSessionForLogin(options?: { keepLiteMode?: boolean }) {
  useCommercialCapabilitiesStore().clear()
  useChatResourcesStore().invalidate()
  useEditorResourcesStore().invalidate()
  useOrganizationStore().clearState()
  useAuthStore().prepareForNewLoginSession({
    keepLiteMode: options?.keepLiteMode === true,
  })
}

