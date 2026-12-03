<template>
  <div class="mt-4 min-w-0 border-t border-line pt-4">
    <div class="mb-3 flex items-start justify-between gap-3">
      <div class="min-w-0 flex-1">
        <h4 class="text-sm font-medium text-ink-strong">
          {{ t("admin.groups.codexModelsManifest.title") }}
        </h4>
        <p class="mt-1 text-xs text-ink-muted">
          {{ t("admin.groups.codexModelsManifest.hint") }}
        </p>
      </div>
      <Toggle
        data-testid="codex-manifest-toggle"
        :aria-label="t('admin.groups.codexModelsManifest.enable')"
        :model-value="config.enabled"
        @update:model-value="emitUpdate({ enabled: $event })"
      />
    </div>

    <div v-if="config.enabled">
      <p
        class="mb-2 text-xs text-ink-muted"
      >
        {{ t("admin.groups.codexModelsManifest.enabledHint") }}
      </p>

      <label :for="searchId" class="input-label">
        {{ t("admin.groups.codexModelsManifest.accounts") }}
      </label>

      <!-- 已选账号标签 -->
      <div
        v-if="config.account_ids.length > 0"
        class="mb-2 flex flex-wrap gap-1.5"
        data-testid="codex-manifest-selected-tags"
      >
        <span
          v-for="id in config.account_ids"
          :key="id"
          class="inline-flex max-w-full items-center gap-1 rounded bg-surface-muted pl-2.5 text-xs font-medium text-ink"
        >
          <span class="min-w-0 break-all py-1">{{ accountLabel(id) }}</span>
          <button
            type="button"
            class="btn btn-ghost btn-icon shrink-0"
            :aria-label="`${t('common.remove')} ${accountLabel(id)}`"
            @click="removeAccount(id)"
          >
            <Icon name="x" size="xs" />
          </button>
        </span>
      </div>

      <!-- 搜索输入 + 下拉 -->
      <div class="relative" ref="searchContainerRef" @keydown.esc.stop="closeDropdown" @focusout="onSearchFocusOut">
        <input
          :id="searchId"
          v-model="searchKeyword"
          type="text"
          class="input text-sm"
          data-testid="codex-manifest-search"
          :aria-invalid="showValidationError || undefined"
          :aria-describedby="showValidationError ? errorId : undefined"
          :placeholder="t('admin.groups.codexModelsManifest.searchPlaceholder')"
          @input="searchAccounts"
          @focus="onSearchFocus"
        />
        <div
          v-if="showDropdown && (searchResults.length > 0 || searchKeyword.trim() !== '')"
          class="workspace-options absolute z-50 mt-1 max-h-48 w-full overflow-auto overscroll-contain"
          data-testid="codex-manifest-dropdown"
        >
          <p
            v-if="searchResults.length === 0"
            class="px-3 py-2 text-sm text-ink-muted"
            data-testid="codex-manifest-search-empty"
          >
            {{ t("admin.groups.codexModelsManifest.searchEmpty") }}
          </p>
          <button
            v-for="account in searchResults"
            :key="account.id"
            type="button"
            class="workspace-option flex w-full items-start text-left text-sm text-ink disabled:cursor-not-allowed"
            :class="{
              'opacity-50': config.account_ids.includes(account.id),
            }"
            :disabled="config.account_ids.includes(account.id)"
            @click="selectAccount(account)"
          >
            <span class="min-w-0 flex-1 break-all">{{ account.name }}</span>
            <span class="shrink-0 text-xs text-ink-muted">#{{ account.id }}</span>
          </button>
        </div>
      </div>

      <!-- 回退子开关 -->
      <div class="mt-3 flex items-start justify-between gap-3">
        <div class="min-w-0 flex-1">
          <p class="text-sm text-ink">
            {{ t("admin.groups.codexModelsManifest.fallback") }}
          </p>
          <p class="mt-1 text-xs text-ink-muted">
            {{ t("admin.groups.codexModelsManifest.fallbackHint") }}
          </p>
        </div>
        <Toggle
          data-testid="codex-manifest-fallback-toggle"
          :aria-label="t('admin.groups.codexModelsManifest.fallback')"
          :model-value="config.fallback_to_scheduler"
          @update:model-value="emitUpdate({ fallback_to_scheduler: $event })"
        />
      </div>

      <p
        v-if="showValidationError"
        :id="errorId"
        class="mt-2 text-xs text-red-600 dark:text-red-400"
        role="alert"
        data-testid="codex-manifest-validation-error"
      >
        {{ t("admin.groups.codexModelsManifest.selectAtLeastOne") }}
      </p>
    </div>
    <p v-else class="text-xs text-ink-muted">
      {{ t("admin.groups.codexModelsManifest.disabledHint") }}
    </p>

    <!-- Independent of pinned accounts: also applies to scheduler discovery. -->
    <div class="mt-3 flex items-start justify-between gap-3">
      <div class="min-w-0 flex-1">
        <label class="text-sm text-gray-700 dark:text-gray-300">
          {{ t("admin.groups.codexModelsManifest.keepHiddenAutoModes") }}
        </label>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
          {{ t("admin.groups.codexModelsManifest.keepHiddenAutoModesHint") }}
        </p>
      </div>
      <Toggle
        data-testid="codex-manifest-keep-hidden-auto-modes-toggle"
        :aria-label="t('admin.groups.codexModelsManifest.keepHiddenAutoModes')"
        :model-value="config.keep_hidden_auto_modes ?? false"
        @update:model-value="emitUpdate({ keep_hidden_auto_modes: $event })"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, useId } from "vue";
import { useI18n } from "vue-i18n";
import Icon from "@/components/icons/Icon.vue";
import Toggle from "@/components/common/Toggle.vue";
import { useKeyedDebouncedSearch } from "@/composables/useKeyedDebouncedSearch";
import { adminAPI } from "@/api/admin";
import type { CodexModelsManifestConfig } from "@/types";

interface SimpleAccount {
  id: number;
  name: string;
}

const props = defineProps<{
  groupId: number;
  modelValue: CodexModelsManifestConfig;
  /** 已选账号 ID → 名称映射；无法解析的 ID 以 #<id> 展示 */
  accountNames?: Record<number, string>;
}>();

const emit = defineEmits<{
  (event: "update:modelValue", value: CodexModelsManifestConfig): void;
}>();

const { t } = useI18n();
const searchId = useId();
const errorId = useId();

// 本次会话内新选账号的名称缓存：props.accountNames 只覆盖打开对话框时已存的
// ID，搜索新选的账号名称由组件自己记住，避免标签闪现 #<id>。
const localNames = ref<Record<number, string>>({});

const config = computed(() => props.modelValue);

const emitUpdate = (patch: Partial<CodexModelsManifestConfig>) => {
  emit("update:modelValue", { ...props.modelValue, ...patch });
};

const accountLabel = (id: number) =>
  props.accountNames?.[id] ?? localNames.value[id] ?? `#${id}`;

const searchKeyword = ref("");
const searchResults = ref<SimpleAccount[]>([]);
const showDropdown = ref(false);
const showValidationError = ref(false);
const searchContainerRef = ref<HTMLElement | null>(null);
const closeDropdown = () => {
  searchContainerRef.value?.querySelector('input')?.focus();
  showDropdown.value = false;
};
const onSearchFocusOut = (event: FocusEvent) => {
  if (!searchContainerRef.value?.contains(event.relatedTarget as Node | null)) {
    showDropdown.value = false;
  }
};

// 点击下拉容器外部时收起（与 GroupsView 模型路由下拉同一模式）。
const handleDocumentClick = (event: MouseEvent) => {
  const target = event.target as HTMLElement;
  if (searchContainerRef.value && !searchContainerRef.value.contains(target)) {
    showDropdown.value = false;
  }
};
onMounted(() => {
  document.addEventListener("click", handleDocumentClick);
});
onUnmounted(() => {
  document.removeEventListener("click", handleDocumentClick);
});

const searchRunner = useKeyedDebouncedSearch<SimpleAccount[]>({
  delay: 300,
  search: async (keyword, { signal }) => {
    const res = await adminAPI.accounts.list(
      1,
      20,
      {
        search: keyword,
        platform: "openai",
        group: String(props.groupId),
      },
      { signal },
    );
    return res.items.map((account) => ({
      id: account.id,
      name: account.name,
    }));
  },
  onSuccess: (_key, result) => {
    searchResults.value = result;
  },
  onError: () => {
    searchResults.value = [];
  },
});

const searchAccounts = () => {
  showDropdown.value = true;
  searchRunner.trigger("codex-manifest", searchKeyword.value);
};

const onSearchFocus = () => {
  showDropdown.value = true;
  if (searchResults.value.length === 0) {
    searchAccounts();
  }
};

const selectAccount = (account: SimpleAccount) => {
  if (props.modelValue.account_ids.includes(account.id)) return;
  localNames.value[account.id] = account.name;
  emitUpdate({
    account_ids: [...props.modelValue.account_ids, account.id],
  });
  searchKeyword.value = "";
  showDropdown.value = false;
  showValidationError.value = false;
};

const removeAccount = (id: number) => {
  emitUpdate({
    account_ids: props.modelValue.account_ids.filter(
      (accountId) => accountId !== id,
    ),
  });
};

/** 校验：开启后至少一个账号。返回是否通过；不通过时展示错误提示。 */
const validate = (): boolean => {
  if (props.modelValue.enabled && props.modelValue.account_ids.length === 0) {
    showValidationError.value = true;
    return false;
  }
  showValidationError.value = false;
  return true;
};

const resetValidation = () => {
  showValidationError.value = false;
};

defineExpose({ validate, resetValidation });
</script>
