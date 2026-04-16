<template>
  <AppLayout>
    <div class="space-y-6">
      <section class="card overflow-hidden">
        <div class="border-b border-gray-100 px-6 py-5 dark:border-dark-700">
          <div class="flex flex-col gap-4 xl:flex-row xl:items-start xl:justify-between">
            <div class="max-w-3xl">
              <p class="text-xs font-semibold uppercase tracking-[0.24em] text-primary-600 dark:text-primary-400">
                {{ t('admin.xraySubscriptions.introTag') }}
              </p>
              <h1 class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">
                {{ t('admin.xraySubscriptions.title') }}
              </h1>
              <p class="mt-3 text-sm leading-6 text-gray-600 dark:text-gray-300">
                {{ t('admin.xraySubscriptions.heroDescription') }}
              </p>
            </div>

            <div class="flex flex-wrap gap-2">
              <button
                type="button"
                class="btn btn-secondary btn-sm"
                :disabled="loading"
                data-test="refresh-xray-page"
                @click="refreshAll"
              >
                <Icon name="refresh" size="md" class="mr-2" :class="loading ? 'animate-spin' : ''" />
                {{ t('common.refresh') }}
              </button>
              <button type="button" class="btn btn-secondary btn-sm" @click="router.push('/admin/settings')">
                {{ t('admin.xraySubscriptions.actions.openSettings') }}
              </button>
              <button type="button" class="btn btn-secondary btn-sm" @click="router.push('/admin/subscriptions')">
                {{ t('admin.xraySubscriptions.actions.openBillingSubscriptions') }}
              </button>
            </div>
          </div>
        </div>

        <div class="grid gap-4 p-6 md:grid-cols-2 xl:grid-cols-4">
          <div class="rounded-2xl border border-sky-200 bg-sky-50/80 p-5 dark:border-sky-900/50 dark:bg-sky-950/30">
            <p class="text-xs font-semibold uppercase tracking-[0.18em] text-sky-700 dark:text-sky-300">
              {{ t('admin.xraySubscriptions.summary.subscriptions') }}
            </p>
            <p class="mt-3 text-3xl font-semibold text-gray-900 dark:text-white">
              {{ subscriptions.length }}
            </p>
          </div>

          <div class="rounded-2xl border border-emerald-200 bg-emerald-50/80 p-5 dark:border-emerald-900/50 dark:bg-emerald-950/30">
            <p class="text-xs font-semibold uppercase tracking-[0.18em] text-emerald-700 dark:text-emerald-300">
              {{ t('admin.xraySubscriptions.summary.nodes') }}
            </p>
            <p class="mt-3 text-3xl font-semibold text-gray-900 dark:text-white">
              {{ allNodes.length }}
            </p>
          </div>

          <div class="rounded-2xl border border-amber-200 bg-amber-50/80 p-5 dark:border-amber-900/50 dark:bg-amber-950/30">
            <p class="text-xs font-semibold uppercase tracking-[0.18em] text-amber-700 dark:text-amber-300">
              {{ t('admin.xraySubscriptions.summary.instances') }}
            </p>
            <p class="mt-3 text-3xl font-semibold text-gray-900 dark:text-white">
              {{ instances.length }}
            </p>
          </div>

          <div class="rounded-2xl border border-violet-200 bg-violet-50/80 p-5 dark:border-violet-900/50 dark:bg-violet-950/30">
            <p class="text-xs font-semibold uppercase tracking-[0.18em] text-violet-700 dark:text-violet-300">
              {{ t('admin.xraySubscriptions.summary.defaultInstance') }}
            </p>
            <p class="mt-3 truncate text-lg font-semibold text-gray-900 dark:text-white">
              {{ defaultInstanceName }}
            </p>
          </div>
        </div>
      </section>

      <section
        v-if="xrayApiUnavailable"
        data-test="xray-api-unavailable"
        class="card border border-amber-200 bg-amber-50/70 px-6 py-6 dark:border-amber-900/50 dark:bg-amber-950/20"
      >
        <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
              {{ t('admin.xraySubscriptions.unavailable.title') }}
            </h2>
            <p class="mt-2 max-w-3xl text-sm leading-6 text-gray-700 dark:text-gray-200">
              {{ t('admin.xraySubscriptions.unavailable.description') }}
            </p>
          </div>

          <div class="flex flex-wrap gap-2">
            <button type="button" class="btn btn-secondary btn-sm" @click="refreshAll">
              {{ t('common.refresh') }}
            </button>
            <button type="button" class="btn btn-secondary btn-sm" @click="router.push('/admin/settings')">
              {{ t('admin.xraySubscriptions.actions.openSettings') }}
            </button>
          </div>
        </div>
      </section>

      <template v-else>
      <div class="grid gap-6 xl:grid-cols-[1.2fr,1fr]">
        <section class="card overflow-hidden">
          <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-5 dark:border-dark-700">
            <div>
              <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
                {{ t('admin.xraySubscriptions.subscriptions.title') }}
              </h2>
              <p class="mt-1 text-sm text-gray-600 dark:text-gray-300">
                {{ t('admin.xraySubscriptions.subscriptions.description') }}
              </p>
            </div>

            <div class="flex flex-wrap gap-2">
              <button
                type="button"
                class="btn btn-secondary btn-sm"
                :disabled="loading"
                @click="refreshSubscriptionsOnly"
              >
                {{ t('common.refresh') }}
              </button>
              <button
                type="button"
                class="btn btn-primary btn-sm"
                data-test="open-create-subscription"
                @click="openCreateSubscriptionDialog"
              >
                <Icon name="plus" size="md" class="mr-2" />
                {{ t('admin.xraySubscriptions.subscriptions.create') }}
              </button>
            </div>
          </div>

          <div v-if="loading" class="px-6 py-12 text-center text-sm text-gray-500 dark:text-gray-400">
            {{ t('common.loading') }}
          </div>

          <EmptyState
            v-else-if="subscriptions.length === 0"
            class="px-6 py-12"
            :title="t('admin.xraySubscriptions.subscriptions.emptyTitle')"
            :description="t('admin.xraySubscriptions.subscriptions.emptyDescription')"
            :action-text="t('admin.xraySubscriptions.subscriptions.create')"
            @action="openCreateSubscriptionDialog"
          />

          <div v-else class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 dark:divide-dark-700">
              <thead class="bg-gray-50 dark:bg-dark-800">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                    {{ t('common.name') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                    {{ t('common.status') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                    {{ t('admin.xraySubscriptions.subscriptions.table.sync') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                    {{ t('admin.xraySubscriptions.subscriptions.table.nodes') }}
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                    {{ t('admin.xraySubscriptions.subscriptions.table.interval') }}
                  </th>
                  <th class="px-6 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                    {{ t('common.actions') }}
                  </th>
                </tr>
              </thead>

              <tbody class="divide-y divide-gray-200 bg-white dark:divide-dark-700 dark:bg-dark-900">
                <tr
                  v-for="subscription in subscriptions"
                  :key="subscription.id"
                  :data-test="`subscription-row-${subscription.id}`"
                  class="cursor-pointer transition-colors hover:bg-gray-50 dark:hover:bg-dark-800"
                  :class="selectedSubscriptionId === subscription.id ? 'bg-primary-50/60 dark:bg-primary-900/10' : ''"
                  @click="selectSubscription(subscription.id)"
                >
                  <td class="px-6 py-4 text-sm">
                    <div class="space-y-1">
                      <div class="font-medium text-gray-900 dark:text-white">
                        {{ subscription.name }}
                      </div>
                      <div class="max-w-xs truncate text-xs text-gray-500 dark:text-gray-400">
                        {{ subscription.url }}
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 text-sm">
                    <span :class="badgeClass(subscription.enabled ? 'success' : 'muted')">
                      {{ subscription.enabled ? t('common.enabled') : t('common.disabled') }}
                    </span>
                  </td>
                  <td class="px-6 py-4 text-sm">
                    <div class="space-y-1">
                      <span :class="badgeClass(syncStatusTone(subscription.last_sync_status))">
                        {{ syncStatusLabel(subscription.last_sync_status) }}
                      </span>
                      <div class="text-xs text-gray-500 dark:text-gray-400">
                        {{ formatTimestamp(subscription.last_sync_at) }}
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 text-sm text-gray-700 dark:text-gray-200">
                    {{ nodeCount(subscription.id) }}
                  </td>
                  <td class="px-6 py-4 text-sm text-gray-700 dark:text-gray-200">
                    {{ t('admin.xraySubscriptions.subscriptions.everyMinutes', { count: subscription.refresh_interval_minutes }) }}
                  </td>
                  <td class="px-6 py-4 text-sm">
                    <div class="flex flex-wrap justify-end gap-2" @click.stop>
                      <button
                        type="button"
                        class="btn btn-secondary btn-xs"
                        :data-test="`sync-subscription-${subscription.id}`"
                        :disabled="syncingSubscriptionId === subscription.id"
                        @click="syncSubscriptionRow(subscription.id)"
                      >
                        {{ syncingSubscriptionId === subscription.id ? t('common.loading') : t('admin.xraySubscriptions.actions.sync') }}
                      </button>
                      <button
                        type="button"
                        class="btn btn-secondary btn-xs"
                        @click="openEditSubscriptionDialog(subscription)"
                      >
                        {{ t('common.edit') }}
                      </button>
                      <button
                        type="button"
                        class="btn btn-danger btn-xs"
                        @click="openDeleteSubscriptionDialog(subscription)"
                      >
                        {{ t('common.delete') }}
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <section class="card overflow-hidden">
          <div class="border-b border-gray-100 px-6 py-5 dark:border-dark-700">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.xraySubscriptions.nodes.title') }}
                </h2>
                <p class="mt-1 text-sm text-gray-600 dark:text-gray-300">
                  {{ selectedSubscription ? selectedSubscription.name : t('admin.xraySubscriptions.nodes.emptyDescription') }}
                </p>
              </div>
              <span v-if="selectedSubscription" class="rounded-full bg-gray-100 px-3 py-1 text-xs font-medium text-gray-600 dark:bg-dark-700 dark:text-gray-300">
                {{ t('admin.xraySubscriptions.nodes.total', { count: selectedNodes.length }) }}
              </span>
            </div>
          </div>

          <div v-if="!selectedSubscription" class="px-6 py-10">
            <EmptyState
              :title="t('admin.xraySubscriptions.nodes.emptyTitle')"
              :description="t('admin.xraySubscriptions.nodes.emptyDescription')"
            />
          </div>

          <template v-else>
            <div class="grid gap-4 border-b border-gray-100 px-6 py-5 dark:border-dark-700 md:grid-cols-2">
              <div>
                <p class="text-xs font-semibold uppercase tracking-[0.18em] text-gray-500 dark:text-gray-400">
                  {{ t('admin.xraySubscriptions.subscriptions.details.url') }}
                </p>
                <p class="mt-2 break-all text-sm text-gray-700 dark:text-gray-200">
                  {{ selectedSubscription.url }}
                </p>
              </div>
              <div>
                <p class="text-xs font-semibold uppercase tracking-[0.18em] text-gray-500 dark:text-gray-400">
                  {{ t('admin.xraySubscriptions.subscriptions.details.userAgent') }}
                </p>
                <p class="mt-2 text-sm text-gray-700 dark:text-gray-200">
                  {{ selectedSubscription.user_agent || t('common.notAvailable') }}
                </p>
              </div>
              <div>
                <p class="text-xs font-semibold uppercase tracking-[0.18em] text-gray-500 dark:text-gray-400">
                  {{ t('admin.xraySubscriptions.subscriptions.details.syncStatus') }}
                </p>
                <div class="mt-2 flex items-center gap-2">
                  <span :class="badgeClass(syncStatusTone(selectedSubscription.last_sync_status))">
                    {{ syncStatusLabel(selectedSubscription.last_sync_status) }}
                  </span>
                  <span class="text-sm text-gray-600 dark:text-gray-300">
                    {{ formatTimestamp(selectedSubscription.last_sync_at) }}
                  </span>
                </div>
              </div>
              <div>
                <p class="text-xs font-semibold uppercase tracking-[0.18em] text-gray-500 dark:text-gray-400">
                  {{ t('admin.xraySubscriptions.subscriptions.details.lastError') }}
                </p>
                <p class="mt-2 text-sm text-gray-700 dark:text-gray-200">
                  {{ selectedSubscription.last_error || t('admin.xraySubscriptions.subscriptions.noError') }}
                </p>
              </div>
            </div>

            <div v-if="selectedNodes.length === 0" class="px-6 py-10">
              <EmptyState
                :title="t('admin.xraySubscriptions.nodes.emptyForSubscriptionTitle')"
                :description="t('admin.xraySubscriptions.nodes.emptyForSubscriptionDescription')"
              />
            </div>

            <div v-else class="space-y-5 px-6 py-5">
              <div class="overflow-x-auto">
                <table class="min-w-full divide-y divide-gray-200 dark:divide-dark-700">
                  <thead class="bg-gray-50 dark:bg-dark-800">
                    <tr>
                      <th class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                        {{ t('common.name') }}
                      </th>
                      <th class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                        {{ t('admin.xraySubscriptions.nodes.table.protocol') }}
                      </th>
                      <th class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                        {{ t('admin.xraySubscriptions.nodes.table.server') }}
                      </th>
                      <th class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                        {{ t('admin.xraySubscriptions.nodes.table.security') }}
                      </th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-200 bg-white dark:divide-dark-700 dark:bg-dark-900">
                    <tr
                      v-for="node in selectedNodes"
                      :key="node.id"
                      :data-test="`node-row-${node.id}`"
                      class="cursor-pointer transition-colors hover:bg-gray-50 dark:hover:bg-dark-800"
                      :class="selectedNodeId === node.id ? 'bg-primary-50/60 dark:bg-primary-900/10' : ''"
                      @click="selectedNodeId = node.id"
                    >
                      <td class="px-4 py-4 text-sm">
                        <div class="space-y-1">
                          <div class="font-medium text-gray-900 dark:text-white">{{ node.name }}</div>
                          <div class="text-xs text-gray-500 dark:text-gray-400">{{ node.node_hash }}</div>
                        </div>
                      </td>
                      <td class="px-4 py-4 text-sm text-gray-700 dark:text-gray-200">
                        {{ node.protocol.toUpperCase() }}
                      </td>
                      <td class="px-4 py-4 text-sm text-gray-700 dark:text-gray-200">
                        {{ node.server }}:{{ node.server_port }}
                      </td>
                      <td class="px-4 py-4 text-sm">
                        <div class="flex flex-wrap gap-2">
                          <span :class="badgeClass(node.tls_enabled ? 'success' : 'muted')">
                            {{ node.tls_enabled ? t('admin.xraySubscriptions.nodes.tlsEnabled') : t('admin.xraySubscriptions.nodes.tlsDisabled') }}
                          </span>
                          <span :class="badgeClass('muted')">
                            {{ node.security_mode || t('common.notAvailable') }}
                          </span>
                          <span :class="badgeClass('muted')">
                            {{ node.network || t('common.notAvailable') }}
                          </span>
                        </div>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <div v-if="selectedNode" class="rounded-2xl border border-gray-200 bg-gray-50/80 p-5 dark:border-dark-700 dark:bg-dark-800/60">
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                      {{ selectedNode.name }}
                    </h3>
                    <p class="mt-1 text-sm text-gray-600 dark:text-gray-300">
                      {{ selectedNode.server }}:{{ selectedNode.server_port }}
                    </p>
                  </div>
                  <div class="flex flex-wrap gap-2">
                    <span :class="badgeClass('muted')">{{ selectedNode.protocol.toUpperCase() }}</span>
                    <span :class="badgeClass('muted')">{{ selectedNode.security_mode || t('common.notAvailable') }}</span>
                  </div>
                </div>

                <div class="mt-4 grid gap-4 lg:grid-cols-2">
                  <div>
                    <p class="text-xs font-semibold uppercase tracking-[0.18em] text-gray-500 dark:text-gray-400">
                      {{ t('admin.xraySubscriptions.nodes.rawLink') }}
                    </p>
                    <pre class="mt-2 overflow-x-auto rounded-xl bg-dark-950 px-4 py-3 text-xs text-emerald-200">{{ selectedNode.raw_link }}</pre>
                  </div>
                  <div>
                    <p class="text-xs font-semibold uppercase tracking-[0.18em] text-gray-500 dark:text-gray-400">
                      {{ t('admin.xraySubscriptions.nodes.metadata') }}
                    </p>
                    <div v-if="selectedNodeMetadataEntries.length > 0" class="mt-2 space-y-2">
                      <div
                        v-for="[key, value] in selectedNodeMetadataEntries"
                        :key="key"
                        class="rounded-xl border border-gray-200 bg-white px-3 py-2 text-sm dark:border-dark-700 dark:bg-dark-900"
                      >
                        <div class="font-medium text-gray-700 dark:text-gray-200">{{ key }}</div>
                        <div class="mt-1 break-all text-gray-600 dark:text-gray-300">{{ formatMetadataValue(value) }}</div>
                      </div>
                    </div>
                    <p v-else class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                      {{ t('admin.xraySubscriptions.nodes.noMetadata') }}
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </template>
        </section>
      </div>

      <section class="card overflow-hidden">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-6 py-5 dark:border-dark-700">
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
              {{ t('admin.xraySubscriptions.instances.title') }}
            </h2>
            <p class="mt-1 text-sm text-gray-600 dark:text-gray-300">
              {{ t('admin.xraySubscriptions.instances.description') }}
            </p>
          </div>

          <div class="flex flex-wrap gap-2">
            <button
              type="button"
              class="btn btn-secondary btn-sm"
              :disabled="loading"
              @click="refreshInstancesOnly"
            >
              {{ t('common.refresh') }}
            </button>
            <button
              type="button"
              class="btn btn-primary btn-sm"
              data-test="open-create-instance"
              :disabled="allNodes.length === 0"
              @click="openCreateInstanceDialog"
            >
              <Icon name="plus" size="md" class="mr-2" />
              {{ t('admin.xraySubscriptions.instances.create') }}
            </button>
          </div>
        </div>

        <div v-if="loading" class="px-6 py-12 text-center text-sm text-gray-500 dark:text-gray-400">
          {{ t('common.loading') }}
        </div>

        <EmptyState
          v-else-if="instances.length === 0"
          class="px-6 py-12"
          :title="t('admin.xraySubscriptions.instances.emptyTitle')"
          :description="t('admin.xraySubscriptions.instances.emptyDescription')"
          :action-text="allNodes.length > 0 ? t('admin.xraySubscriptions.instances.create') : ''"
          @action="openCreateInstanceDialog"
        />

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-dark-700">
            <thead class="bg-gray-50 dark:bg-dark-800">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('common.name') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('admin.xraySubscriptions.instances.table.node') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('admin.xraySubscriptions.instances.table.listen') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('common.status') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('admin.xraySubscriptions.instances.table.flags') }}
                </th>
                <th class="px-6 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400">
                  {{ t('common.actions') }}
                </th>
              </tr>
            </thead>

            <tbody class="divide-y divide-gray-200 bg-white dark:divide-dark-700 dark:bg-dark-900">
              <tr
                v-for="instance in instances"
                :key="instance.id"
                :data-test="`instance-row-${instance.id}`"
                class="transition-colors hover:bg-gray-50 dark:hover:bg-dark-800"
              >
                <td class="px-6 py-4 text-sm">
                  <div class="space-y-1">
                    <div class="flex items-center gap-2">
                      <span class="font-medium text-gray-900 dark:text-white">{{ instance.name }}</span>
                      <span v-if="instance.is_default" :class="badgeClass('accent')">
                        {{ t('admin.xraySubscriptions.instances.defaultBadge') }}
                      </span>
                    </div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">
                      PID: {{ instance.pid ?? t('common.notAvailable') }}
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 text-sm text-gray-700 dark:text-gray-200">
                  <div class="space-y-1">
                    <div>{{ nodeLabel(instance.node_id) }}</div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">{{ nodeSubscriptionName(instance.node_id) }}</div>
                  </div>
                </td>
                <td class="px-6 py-4 text-sm text-gray-700 dark:text-gray-200">
                  <div class="space-y-1">
                    <div>{{ instance.listen_host }}:{{ instance.listen_port }}</div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">{{ instance.inbound_type }}</div>
                  </div>
                </td>
                <td class="px-6 py-4 text-sm">
                  <div class="space-y-1">
                    <span :class="badgeClass(instanceStatusTone(instance.status))">
                      {{ instanceStatusLabel(instance.status) }}
                    </span>
                    <div class="text-xs text-gray-500 dark:text-gray-400">
                      {{ instance.last_error || t('admin.xraySubscriptions.instances.noError') }}
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 text-sm">
                  <div class="flex flex-wrap gap-2">
                    <span :class="badgeClass(instance.enabled ? 'success' : 'muted')">
                      {{ instance.enabled ? t('common.enabled') : t('common.disabled') }}
                    </span>
                    <span :class="badgeClass(instance.auto_start ? 'accent' : 'muted')">
                      {{ instance.auto_start ? t('admin.xraySubscriptions.instances.autoStartEnabled') : t('admin.xraySubscriptions.instances.autoStartDisabled') }}
                    </span>
                  </div>
                </td>
                <td class="px-6 py-4 text-sm">
                  <div class="flex flex-wrap justify-end gap-2">
                    <button
                      type="button"
                      class="btn btn-secondary btn-xs"
                      @click="openEditInstanceDialog(instance)"
                    >
                      {{ t('common.edit') }}
                    </button>
                    <button
                      v-if="instance.status !== 'running' && instance.status !== 'starting'"
                      type="button"
                      class="btn btn-secondary btn-xs"
                      :data-test="`start-instance-${instance.id}`"
                      :disabled="instanceActionId === instance.id"
                      @click="startInstanceRow(instance.id)"
                    >
                      {{ t('admin.xraySubscriptions.actions.start') }}
                    </button>
                    <button
                      v-else
                      type="button"
                      class="btn btn-secondary btn-xs"
                      :data-test="`stop-instance-${instance.id}`"
                      :disabled="instanceActionId === instance.id"
                      @click="stopInstanceRow(instance.id)"
                    >
                      {{ t('admin.xraySubscriptions.actions.stop') }}
                    </button>
                    <button
                      type="button"
                      class="btn btn-secondary btn-xs"
                      :data-test="`set-default-instance-${instance.id}`"
                      :disabled="instance.is_default || instanceActionId === instance.id"
                      @click="setDefaultInstanceRow(instance.id)"
                    >
                      {{ t('admin.xraySubscriptions.actions.setDefault') }}
                    </button>
                    <button
                      type="button"
                      class="btn btn-danger btn-xs"
                      @click="openDeleteInstanceDialog(instance)"
                    >
                      {{ t('common.delete') }}
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
      </template>
    </div>

    <BaseDialog
      :show="showSubscriptionDialog"
      :title="subscriptionDialogTitle"
      width="wide"
      @close="showSubscriptionDialog = false"
    >
      <form class="space-y-4" data-test="submit-subscription-form" @submit.prevent="submitSubscriptionForm">
        <div class="grid gap-4 md:grid-cols-2">
          <label class="block">
            <span class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-200">
              {{ t('common.name') }}
            </span>
            <input
              v-model="subscriptionForm.name"
              data-test="subscription-form-name"
              type="text"
              class="input"
            />
          </label>

          <label class="block">
            <span class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-200">
              {{ t('admin.xraySubscriptions.subscriptions.form.refreshInterval') }}
            </span>
            <input
              v-model.number="subscriptionForm.refreshIntervalMinutes"
              data-test="subscription-form-refresh-interval"
              type="number"
              min="1"
              class="input"
            />
          </label>
        </div>

        <label class="block">
          <span class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-200">
            {{ t('admin.xraySubscriptions.subscriptions.form.url') }}
          </span>
          <input
            v-model="subscriptionForm.url"
            data-test="subscription-form-url"
            type="url"
            class="input"
          />
        </label>

        <label class="block">
          <span class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-200">
            {{ t('admin.xraySubscriptions.subscriptions.form.userAgent') }}
          </span>
          <input
            v-model="subscriptionForm.userAgent"
            data-test="subscription-form-user-agent"
            type="text"
            class="input"
          />
        </label>

        <label class="flex items-center gap-3 rounded-2xl border border-gray-200 px-4 py-3 text-sm text-gray-700 dark:border-dark-700 dark:text-gray-200">
          <input
            v-model="subscriptionForm.enabled"
            data-test="subscription-form-enabled"
            type="checkbox"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
          />
          {{ t('admin.xraySubscriptions.subscriptions.form.enabled') }}
        </label>
      </form>

      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" @click="showSubscriptionDialog = false">
            {{ t('common.cancel') }}
          </button>
          <button type="button" class="btn btn-primary" :disabled="subscriptionSaving" @click="submitSubscriptionForm">
            {{ subscriptionSaving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="showInstanceDialog"
      :title="instanceDialogTitle"
      width="wide"
      @close="showInstanceDialog = false"
    >
      <form class="space-y-4" data-test="submit-instance-form" @submit.prevent="submitInstanceForm">
        <div class="grid gap-4 md:grid-cols-2">
          <label class="block">
            <span class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-200">
              {{ t('common.name') }}
            </span>
            <input
              v-model="instanceForm.name"
              data-test="instance-form-name"
              type="text"
              class="input"
            />
          </label>

          <label class="block">
            <span class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-200">
              {{ t('admin.xraySubscriptions.instances.form.node') }}
            </span>
            <select
              v-model.number="instanceForm.nodeId"
              data-test="instance-form-node"
              class="input"
            >
              <option :value="0">{{ t('common.selectOption') }}</option>
              <option v-for="node in nodeOptions" :key="node.id" :value="node.id">
                {{ node.subscriptionName }} / {{ node.name }}
              </option>
            </select>
          </label>
        </div>

        <div class="grid gap-4 md:grid-cols-2">
          <label class="block">
            <span class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-200">
              {{ t('admin.xraySubscriptions.instances.form.listenHost') }}
            </span>
            <input
              v-model="instanceForm.listenHost"
              data-test="instance-form-listen-host"
              type="text"
              class="input"
            />
          </label>

          <label class="block">
            <span class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-200">
              {{ t('admin.xraySubscriptions.instances.form.listenPort') }}
            </span>
            <input
              v-model="instanceForm.listenPort"
              data-test="instance-form-listen-port"
              type="number"
              min="1"
              class="input"
            />
          </label>
        </div>

        <div class="grid gap-4 md:grid-cols-2">
          <label class="block">
            <span class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-200">
              {{ t('admin.xraySubscriptions.instances.form.inboundType') }}
            </span>
            <select v-model="instanceForm.inboundType" class="input">
              <option value="socks5">socks5</option>
            </select>
          </label>

          <div class="grid gap-3 sm:grid-cols-2">
            <label class="flex items-center gap-3 rounded-2xl border border-gray-200 px-4 py-3 text-sm text-gray-700 dark:border-dark-700 dark:text-gray-200">
              <input
                v-model="instanceForm.enabled"
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              />
              {{ t('admin.xraySubscriptions.instances.form.enabled') }}
            </label>

            <label class="flex items-center gap-3 rounded-2xl border border-gray-200 px-4 py-3 text-sm text-gray-700 dark:border-dark-700 dark:text-gray-200">
              <input
                v-model="instanceForm.autoStart"
                data-test="instance-form-auto-start"
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              />
              {{ t('admin.xraySubscriptions.instances.form.autoStart') }}
            </label>
          </div>
        </div>

        <label
          v-if="instanceDialogMode === 'create'"
          class="flex items-center gap-3 rounded-2xl border border-gray-200 px-4 py-3 text-sm text-gray-700 dark:border-dark-700 dark:text-gray-200"
        >
          <input
            v-model="instanceForm.isDefault"
            type="checkbox"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
          />
          {{ t('admin.xraySubscriptions.instances.form.isDefault') }}
        </label>
      </form>

      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" @click="showInstanceDialog = false">
            {{ t('common.cancel') }}
          </button>
          <button type="button" class="btn btn-primary" :disabled="instanceSaving" @click="submitInstanceForm">
            {{ instanceSaving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <ConfirmDialog
      :show="!!subscriptionToDelete"
      :title="t('admin.xraySubscriptions.confirm.deleteSubscriptionTitle')"
      :message="t('admin.xraySubscriptions.confirm.deleteSubscriptionMessage', { name: subscriptionToDelete?.name || '' })"
      danger
      @cancel="subscriptionToDelete = null"
      @confirm="confirmDeleteSubscription"
    />

    <ConfirmDialog
      :show="!!instanceToDelete"
      :title="t('admin.xraySubscriptions.confirm.deleteInstanceTitle')"
      :message="t('admin.xraySubscriptions.confirm.deleteInstanceMessage', { name: instanceToDelete?.name || '' })"
      danger
      @cancel="instanceToDelete = null"
      @confirm="confirmDeleteInstance"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

import { adminAPI } from '@/api/admin'
import type {
  CreateXrayInstanceRequest,
  CreateXraySubscriptionRequest,
  UpdateXrayInstanceRequest,
  UpdateXraySubscriptionRequest,
  XrayInstance,
  XrayNode,
  XraySubscription,
} from '@/api/admin/xray'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

type BadgeTone = 'success' | 'warning' | 'danger' | 'accent' | 'muted'

interface NodeOption extends XrayNode {
  subscriptionName: string
}

const router = useRouter()
const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const xrayApiUnavailable = ref(false)
const subscriptions = ref<XraySubscription[]>([])
const instances = ref<XrayInstance[]>([])
const nodesBySubscription = ref<Record<number, XrayNode[]>>({})

const selectedSubscriptionId = ref<number | null>(null)
const selectedNodeId = ref<number | null>(null)

const showSubscriptionDialog = ref(false)
const showInstanceDialog = ref(false)
const subscriptionDialogMode = ref<'create' | 'edit'>('create')
const instanceDialogMode = ref<'create' | 'edit'>('create')
const subscriptionSaving = ref(false)
const instanceSaving = ref(false)

const syncingSubscriptionId = ref<number | null>(null)
const instanceActionId = ref<number | null>(null)

const subscriptionToDelete = ref<XraySubscription | null>(null)
const instanceToDelete = ref<XrayInstance | null>(null)

const subscriptionForm = reactive({
  id: null as number | null,
  name: '',
  url: '',
  userAgent: '',
  refreshIntervalMinutes: 60,
  enabled: true,
})

const instanceForm = reactive({
  id: null as number | null,
  name: '',
  nodeId: 0,
  enabled: true,
  isDefault: false,
  listenHost: '127.0.0.1',
  listenPort: '',
  inboundType: 'socks5',
  autoStart: false,
})

const selectedSubscription = computed(() =>
  subscriptions.value.find((item) => item.id === selectedSubscriptionId.value) ?? null
)

const selectedNodes = computed(() => {
  if (!selectedSubscriptionId.value) {
    return []
  }
  return nodesBySubscription.value[selectedSubscriptionId.value] ?? []
})

const selectedNode = computed(() =>
  selectedNodes.value.find((item) => item.id === selectedNodeId.value) ?? selectedNodes.value[0] ?? null
)

const selectedNodeMetadataEntries = computed(() =>
  Object.entries(selectedNode.value?.metadata ?? {})
)

const allNodes = computed(() =>
  subscriptions.value.flatMap((subscription) => nodesBySubscription.value[subscription.id] ?? [])
)

const nodeMap = computed(() => {
  const map = new Map<number, XrayNode>()
  for (const node of allNodes.value) {
    map.set(node.id, node)
  }
  return map
})

const subscriptionMap = computed(() => {
  const map = new Map<number, XraySubscription>()
  for (const subscription of subscriptions.value) {
    map.set(subscription.id, subscription)
  }
  return map
})

const nodeOptions = computed<NodeOption[]>(() =>
  subscriptions.value.flatMap((subscription) =>
    (nodesBySubscription.value[subscription.id] ?? []).map((node) => ({
      ...node,
      subscriptionName: subscription.name,
    }))
  )
)

const defaultInstanceName = computed(() => {
  const instance = instances.value.find((item) => item.is_default)
  return instance?.name || t('admin.xraySubscriptions.summary.none')
})

const subscriptionDialogTitle = computed(() =>
  subscriptionDialogMode.value === 'create'
    ? t('admin.xraySubscriptions.subscriptions.createTitle')
    : t('admin.xraySubscriptions.subscriptions.editTitle')
)

const instanceDialogTitle = computed(() =>
  instanceDialogMode.value === 'create'
    ? t('admin.xraySubscriptions.instances.createTitle')
    : t('admin.xraySubscriptions.instances.editTitle')
)

const badgeClass = (tone: BadgeTone): string => {
  const toneMap: Record<BadgeTone, string> = {
    success: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-300',
    warning: 'bg-amber-100 text-amber-700 dark:bg-amber-950/40 dark:text-amber-300',
    danger: 'bg-red-100 text-red-700 dark:bg-red-950/40 dark:text-red-300',
    accent: 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300',
    muted: 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-300',
  }
  return `inline-flex items-center rounded-full px-2.5 py-1 text-xs font-medium ${toneMap[tone]}`
}

const syncStatusTone = (status: string): BadgeTone => {
  switch (status) {
    case 'success':
      return 'success'
    case 'error':
      return 'danger'
    default:
      return 'warning'
  }
}

const instanceStatusTone = (status: string): BadgeTone => {
  switch (status) {
    case 'running':
      return 'success'
    case 'starting':
    case 'stopping':
      return 'warning'
    case 'error':
      return 'danger'
    default:
      return 'muted'
  }
}

const syncStatusLabel = (status: string): string => {
  switch (status) {
    case 'success':
      return t('admin.xraySubscriptions.status.sync.success')
    case 'error':
      return t('admin.xraySubscriptions.status.sync.error')
    default:
      return t('admin.xraySubscriptions.status.sync.never')
  }
}

const instanceStatusLabel = (status: string): string => {
  switch (status) {
    case 'running':
      return t('admin.xraySubscriptions.status.instance.running')
    case 'starting':
      return t('admin.xraySubscriptions.status.instance.starting')
    case 'stopping':
      return t('admin.xraySubscriptions.status.instance.stopping')
    case 'error':
      return t('admin.xraySubscriptions.status.instance.error')
    default:
      return t('admin.xraySubscriptions.status.instance.stopped')
  }
}

const formatTimestamp = (timestamp: number | null): string => {
  if (!timestamp) {
    return t('common.time.never')
  }

  try {
    return new Intl.DateTimeFormat(undefined, {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    }).format(new Date(timestamp))
  } catch {
    return new Date(timestamp).toLocaleString()
  }
}

const formatMetadataValue = (value: unknown): string => {
  if (value == null) {
    return t('common.notAvailable')
  }
  if (typeof value === 'string') {
    return value
  }
  try {
    return JSON.stringify(value)
  } catch {
    return String(value)
  }
}

const isNotFoundError = (error: unknown): boolean =>
  typeof error === 'object' &&
  error !== null &&
  'status' in error &&
  Number((error as { status?: number }).status) === 404

const markXrayApiUnavailable = (): void => {
  xrayApiUnavailable.value = true
  subscriptions.value = []
  instances.value = []
  nodesBySubscription.value = {}
  selectedSubscriptionId.value = null
  selectedNodeId.value = null
}

const nodeCount = (subscriptionId: number): number =>
  (nodesBySubscription.value[subscriptionId] ?? []).length

const nodeLabel = (nodeId: number): string =>
  nodeMap.value.get(nodeId)?.name || `#${nodeId}`

const nodeSubscriptionName = (nodeId: number): string => {
  const node = nodeMap.value.get(nodeId)
  if (!node) {
    return t('common.notAvailable')
  }
  return subscriptionMap.value.get(node.subscription_id)?.name || t('common.notAvailable')
}

const ensureSelections = (preferredSubscriptionId?: number | null): void => {
  const currentSubscriptionId = preferredSubscriptionId ?? selectedSubscriptionId.value
  const nextSubscription =
    subscriptions.value.find((item) => item.id === currentSubscriptionId) ??
    subscriptions.value[0] ??
    null

  selectedSubscriptionId.value = nextSubscription?.id ?? null

  if (!nextSubscription) {
    selectedNodeId.value = null
    return
  }

  const currentNodes = nodesBySubscription.value[nextSubscription.id] ?? []
  const nextNode =
    currentNodes.find((item) => item.id === selectedNodeId.value) ??
    currentNodes[0] ??
    null
  selectedNodeId.value = nextNode?.id ?? null
}

const replaceSubscription = (subscription: XraySubscription): void => {
  const index = subscriptions.value.findIndex((item) => item.id === subscription.id)
  if (index === -1) {
    subscriptions.value = [subscription, ...subscriptions.value]
    return
  }
  subscriptions.value.splice(index, 1, subscription)
}

const replaceInstance = (instance: XrayInstance): void => {
  const index = instances.value.findIndex((item) => item.id === instance.id)
  if (index === -1) {
    instances.value = [instance, ...instances.value]
    return
  }
  instances.value.splice(index, 1, instance)
}

const setDefaultInstanceLocally = (instance: XrayInstance): void => {
  const current = instances.value.find((item) => item.id === instance.id)
  const merged = current
    ? {
        ...instance,
        status: current.status,
        pid: current.pid,
        last_error: current.last_error,
        last_started_at: current.last_started_at,
        last_stopped_at: current.last_stopped_at,
      }
    : instance

  instances.value = instances.value.map((item) => ({
    ...item,
    is_default: item.id === instance.id,
  }))
  replaceInstance(merged)
}

const resetSubscriptionForm = (): void => {
  subscriptionForm.id = null
  subscriptionForm.name = ''
  subscriptionForm.url = ''
  subscriptionForm.userAgent = ''
  subscriptionForm.refreshIntervalMinutes = 60
  subscriptionForm.enabled = true
}

const resetInstanceForm = (): void => {
  instanceForm.id = null
  instanceForm.name = ''
  instanceForm.nodeId = 0
  instanceForm.enabled = true
  instanceForm.isDefault = false
  instanceForm.listenHost = '127.0.0.1'
  instanceForm.listenPort = ''
  instanceForm.inboundType = 'socks5'
  instanceForm.autoStart = false
}

const loadSubscriptionsAndNodes = async (preferredSubscriptionId?: number | null): Promise<void> => {
  const items = await adminAPI.xray.listSubscriptions()
  subscriptions.value = items

  const entries = await Promise.all(
    items.map(async (subscription) => {
      const nodes = await adminAPI.xray.listNodesBySubscription(subscription.id)
      return [subscription.id, nodes] as const
    })
  )

  nodesBySubscription.value = Object.fromEntries(entries)
  ensureSelections(preferredSubscriptionId)
}

const loadInstances = async (): Promise<void> => {
  instances.value = await adminAPI.xray.listInstances()
}

const refreshAll = async (): Promise<void> => {
  loading.value = true
  xrayApiUnavailable.value = false
  try {
    await Promise.all([
      loadSubscriptionsAndNodes(selectedSubscriptionId.value),
      loadInstances(),
    ])
  } catch (error) {
    if (isNotFoundError(error)) {
      markXrayApiUnavailable()
      return
    }
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.loadFailed'))
    )
  } finally {
    loading.value = false
  }
}

const refreshSubscriptionsOnly = async (): Promise<void> => {
  loading.value = true
  xrayApiUnavailable.value = false
  try {
    await loadSubscriptionsAndNodes(selectedSubscriptionId.value)
  } catch (error) {
    if (isNotFoundError(error)) {
      markXrayApiUnavailable()
      return
    }
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.loadFailed'))
    )
  } finally {
    loading.value = false
  }
}

const refreshInstancesOnly = async (): Promise<void> => {
  loading.value = true
  xrayApiUnavailable.value = false
  try {
    await loadInstances()
  } catch (error) {
    if (isNotFoundError(error)) {
      markXrayApiUnavailable()
      return
    }
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.loadFailed'))
    )
  } finally {
    loading.value = false
  }
}

const selectSubscription = (subscriptionId: number): void => {
  selectedSubscriptionId.value = subscriptionId
  const nodes = nodesBySubscription.value[subscriptionId] ?? []
  selectedNodeId.value = nodes[0]?.id ?? null
}

const openCreateSubscriptionDialog = (): void => {
  subscriptionDialogMode.value = 'create'
  resetSubscriptionForm()
  showSubscriptionDialog.value = true
}

const openEditSubscriptionDialog = (subscription: XraySubscription): void => {
  subscriptionDialogMode.value = 'edit'
  subscriptionForm.id = subscription.id
  subscriptionForm.name = subscription.name
  subscriptionForm.url = subscription.url
  subscriptionForm.userAgent = subscription.user_agent
  subscriptionForm.refreshIntervalMinutes = subscription.refresh_interval_minutes
  subscriptionForm.enabled = subscription.enabled
  showSubscriptionDialog.value = true
}

const openDeleteSubscriptionDialog = (subscription: XraySubscription): void => {
  subscriptionToDelete.value = subscription
}

const submitSubscriptionForm = async (): Promise<void> => {
  const name = subscriptionForm.name.trim()
  const url = subscriptionForm.url.trim()
  const refreshInterval = Number(subscriptionForm.refreshIntervalMinutes)

  if (!name) {
    appStore.showError(t('admin.xraySubscriptions.validation.subscriptionNameRequired'))
    return
  }
  if (!url) {
    appStore.showError(t('admin.xraySubscriptions.validation.subscriptionUrlRequired'))
    return
  }
  if (!Number.isFinite(refreshInterval) || refreshInterval <= 0) {
    appStore.showError(t('admin.xraySubscriptions.validation.refreshIntervalInvalid'))
    return
  }

  subscriptionSaving.value = true
  try {
    const payload: CreateXraySubscriptionRequest = {
      name,
      url,
      enabled: subscriptionForm.enabled,
      user_agent: subscriptionForm.userAgent.trim(),
      refresh_interval_minutes: refreshInterval,
    }

    if (subscriptionDialogMode.value === 'create') {
      const created = await adminAPI.xray.createSubscription(payload)
      await loadSubscriptionsAndNodes(created.id)
      appStore.showSuccess(t('admin.xraySubscriptions.messages.subscriptionCreated'))
    } else if (subscriptionForm.id != null) {
      const updated = await adminAPI.xray.updateSubscription(
        subscriptionForm.id,
        payload as UpdateXraySubscriptionRequest
      )
      replaceSubscription(updated)
      await loadSubscriptionsAndNodes(updated.id)
      appStore.showSuccess(t('admin.xraySubscriptions.messages.subscriptionUpdated'))
    }

    showSubscriptionDialog.value = false
  } catch (error) {
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.subscriptionSaveFailed'))
    )
  } finally {
    subscriptionSaving.value = false
  }
}

const confirmDeleteSubscription = async (): Promise<void> => {
  if (!subscriptionToDelete.value) {
    return
  }

  try {
    await adminAPI.xray.deleteSubscription(subscriptionToDelete.value.id)
    subscriptionToDelete.value = null
    await Promise.all([
      loadSubscriptionsAndNodes(selectedSubscriptionId.value),
      loadInstances(),
    ])
    appStore.showSuccess(t('admin.xraySubscriptions.messages.subscriptionDeleted'))
  } catch (error) {
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.subscriptionDeleteFailed'))
    )
  }
}

const syncSubscriptionRow = async (subscriptionId: number): Promise<void> => {
  syncingSubscriptionId.value = subscriptionId
  try {
    const result = await adminAPI.xray.syncSubscription(subscriptionId)
    replaceSubscription(result.subscription)
    nodesBySubscription.value = {
      ...nodesBySubscription.value,
      [subscriptionId]: result.nodes,
    }
    ensureSelections(subscriptionId)
    await loadInstances()
    appStore.showSuccess(t('admin.xraySubscriptions.messages.subscriptionSynced'))
  } catch (error) {
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.subscriptionSyncFailed'))
    )
  } finally {
    syncingSubscriptionId.value = null
  }
}

const openCreateInstanceDialog = (): void => {
  instanceDialogMode.value = 'create'
  resetInstanceForm()
  instanceForm.nodeId = selectedNode.value?.id ?? allNodes.value[0]?.id ?? 0
  showInstanceDialog.value = true
}

const openEditInstanceDialog = (instance: XrayInstance): void => {
  instanceDialogMode.value = 'edit'
  instanceForm.id = instance.id
  instanceForm.name = instance.name
  instanceForm.nodeId = instance.node_id
  instanceForm.enabled = instance.enabled
  instanceForm.isDefault = instance.is_default
  instanceForm.listenHost = instance.listen_host
  instanceForm.listenPort = String(instance.listen_port)
  instanceForm.inboundType = instance.inbound_type || 'socks5'
  instanceForm.autoStart = instance.auto_start
  showInstanceDialog.value = true
}

const openDeleteInstanceDialog = (instance: XrayInstance): void => {
  instanceToDelete.value = instance
}

const submitInstanceForm = async (): Promise<void> => {
  const name = instanceForm.name.trim()
  const nodeId = Number(instanceForm.nodeId)
  const listenHost = instanceForm.listenHost.trim()
  const listenPortInput = String(instanceForm.listenPort ?? '').trim()
  const listenPort = listenPortInput === '' ? undefined : Number(listenPortInput)

  if (!name) {
    appStore.showError(t('admin.xraySubscriptions.validation.instanceNameRequired'))
    return
  }
  if (!Number.isFinite(nodeId) || nodeId <= 0) {
    appStore.showError(t('admin.xraySubscriptions.validation.instanceNodeRequired'))
    return
  }
  if (!listenHost) {
    appStore.showError(t('admin.xraySubscriptions.validation.listenHostRequired'))
    return
  }
  if (listenPort !== undefined && (!Number.isFinite(listenPort) || listenPort <= 0)) {
    appStore.showError(t('admin.xraySubscriptions.validation.listenPortInvalid'))
    return
  }

  instanceSaving.value = true
  try {
    const payload: CreateXrayInstanceRequest = {
      name,
      node_id: nodeId,
      enabled: instanceForm.enabled,
      listen_host: listenHost,
      inbound_type: instanceForm.inboundType || 'socks5',
      auto_start: instanceForm.autoStart,
      is_default: instanceDialogMode.value === 'create' ? instanceForm.isDefault : false,
    }

    if (listenPort !== undefined) {
      payload.listen_port = listenPort
    }

    if (instanceDialogMode.value === 'create') {
      const created = await adminAPI.xray.createInstance(payload)
      if (created.is_default) {
        setDefaultInstanceLocally(created)
      } else {
        replaceInstance(created)
      }
      await loadInstances()
      appStore.showSuccess(t('admin.xraySubscriptions.messages.instanceCreated'))
    } else if (instanceForm.id != null) {
      const updatePayload: UpdateXrayInstanceRequest = {
        name,
        node_id: nodeId,
        enabled: instanceForm.enabled,
        listen_host: listenHost,
        inbound_type: instanceForm.inboundType || 'socks5',
        auto_start: instanceForm.autoStart,
      }
      if (listenPort !== undefined) {
        updatePayload.listen_port = listenPort
      }

      const updated = await adminAPI.xray.updateInstance(instanceForm.id, updatePayload)
      replaceInstance(updated)
      await loadInstances()
      appStore.showSuccess(t('admin.xraySubscriptions.messages.instanceUpdated'))
    }

    showInstanceDialog.value = false
  } catch (error) {
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.instanceSaveFailed'))
    )
  } finally {
    instanceSaving.value = false
  }
}

const confirmDeleteInstance = async (): Promise<void> => {
  if (!instanceToDelete.value) {
    return
  }

  try {
    await adminAPI.xray.deleteInstance(instanceToDelete.value.id)
    instanceToDelete.value = null
    await loadInstances()
    appStore.showSuccess(t('admin.xraySubscriptions.messages.instanceDeleted'))
  } catch (error) {
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.instanceDeleteFailed'))
    )
  }
}

const startInstanceRow = async (instanceId: number): Promise<void> => {
  instanceActionId.value = instanceId
  try {
    const updated = await adminAPI.xray.startInstance(instanceId)
    replaceInstance(updated)
    appStore.showSuccess(t('admin.xraySubscriptions.messages.instanceStarted'))
  } catch (error) {
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.instanceActionFailed'))
    )
  } finally {
    instanceActionId.value = null
  }
}

const stopInstanceRow = async (instanceId: number): Promise<void> => {
  instanceActionId.value = instanceId
  try {
    const updated = await adminAPI.xray.stopInstance(instanceId)
    replaceInstance(updated)
    appStore.showSuccess(t('admin.xraySubscriptions.messages.instanceStopped'))
  } catch (error) {
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.instanceActionFailed'))
    )
  } finally {
    instanceActionId.value = null
  }
}

const setDefaultInstanceRow = async (instanceId: number): Promise<void> => {
  instanceActionId.value = instanceId
  try {
    const updated = await adminAPI.xray.setDefaultInstance(instanceId)
    setDefaultInstanceLocally(updated)
    appStore.showSuccess(t('admin.xraySubscriptions.messages.defaultInstanceSet'))
  } catch (error) {
    appStore.showError(
      extractApiErrorMessage(error, t('admin.xraySubscriptions.messages.instanceActionFailed'))
    )
  } finally {
    instanceActionId.value = null
  }
}

onMounted(() => {
  void refreshAll()
})
</script>
