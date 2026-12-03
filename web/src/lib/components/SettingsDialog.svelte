<!--
  Settings, as a dialog with its own left-hand navigation.

  Sections rather than one long column because they answer different questions
  and are visited for different reasons: Refresh and Appearance are adjusted
  occasionally, Data is a policy decision made once, and Credits is an
  obligation nobody browses for fun but everybody must be able to find.

  Refresh lives here rather than as a button in the toolbar. A refresh control
  on the main surface implies refreshing is something you do — it is not, the
  views poll on their own. What an operator occasionally wants to change is how
  *often*, and that is a setting, not an action. The manual refresh remains a
  keyboard shortcut, because the one time you genuinely want it is right after
  changing something with kubectl.
-->
<script lang="ts">
  import { escapeLayer, type EscapeClaim } from '$lib/escape'
  import { modal } from '$lib/modal'
  import {
    preferences,
    REFRESH_INTERVALS,
    DETAIL_MAX_REM,
  DETAIL_MAX_SHARE,
  DETAIL_MIN_REM,
  DETAIL_WIDTHS,
  PAGE_SIZES,
    THEME_PREFERENCES,
    THEME_LABELS,
    THRESHOLD_SCOPES,
    TIMELINE_CLUSTER_LIMITS,
    TIMELINE_OBJECT_LIMITS,
    USAGE_WINDOWS,
    type PageSize,
    type PodMeasure,
    type ThresholdScope,
    type TimelineClusterLimit,
    type TimelineObjectLimit,
  } from '$stores/preferences.svelte'
  import { timeline } from '$stores/timeline.svelte'

  /**
   * What each scope governs, in the operator's terms.
   *
   * Named after the SCREEN rather than after what is measured, because that
   * is the promise being made: the section called Nodes changes the node
   * list, and nothing else. The node load bars on the overview belong to the
   * overview, which is where somebody adjusting "Overview" would look for the
   * effect of what they just changed.
   */
  const SCOPE_META: Record<ThresholdScope, { name: string; detail: string }> = {
    overview: {
      name: 'Overview',
      detail:
        'Cluster capacity, node load and pod slots on the cluster dashboard — the bars you glance at to decide whether anything needs attention.',
    },
    nodes: {
      name: 'Nodes',
      detail: 'CPU and memory in the node list, measured against each node’s allocatable capacity.',
    },
    pods: {
      name: 'Pods',
      detail:
        'CPU and memory in the pod list. Amber and red always come from how close a pod is to its limits — to being throttled, or OOMKilled — and a pod that declares no limit has no ceiling to be near.',
    },
  }
  import {
    historySettings,
    RETENTION_OPTIONS,
    SAMPLING_INTERVALS,
  } from '$stores/history.svelte'
  import { shortcut } from '$stores/shortcuts.svelte'
  import { MAX_UI_ZOOM_LEVEL, MIN_UI_ZOOM_LEVEL, uiZoomPercent } from '$lib/uiZoom'
  import { updates } from '$stores/updates.svelte'
  import { notifications } from '$stores/notifications.svelte'
  import Button from './Button.svelte'
  import CreditsPane from './CreditsPane.svelte'
  import AboutPane from './AboutPane.svelte'
  import { settingsDialog } from '$stores/settingsDialog.svelte'
  import {
    ALERT_SEVERITIES,
    ALERT_SOUNDS,
    SEVERITY_LABELS,
    SILENT,
    alertPlayer,
  } from '$stores/alerts.svelte'
  import Radio from './Radio.svelte'
  import Checkbox from './Checkbox.svelte'
  import Select from './Select.svelte'
  import GaugeTrack from './GaugeTrack.svelte'
  import SettingsTransfer from './SettingsTransfer.svelte'
  import ShortcutSettings from './ShortcutSettings.svelte'
  import KubeconfigSources from './KubeconfigSources.svelte'
  import ClusterSettingsPane from './ClusterSettingsPane.svelte'
  import TerminalImagesPane from './TerminalImagesPane.svelte'
  import HelpButton from './HelpButton.svelte'
  import ProxyPane from './ProxyPane.svelte'
  import { kubeconfigSources } from '$stores/kubeconfigSources.svelte'
  import {
    ArrowLeftRight,
    Bell,
    Database,
    FolderCog,
    Gauge,
    Globe,
    Info,
    Keyboard,
    Palette,
    Play,
    RefreshCw,
    Scale,
    Server,
    SquareTerminal,
    X,
  } from '@lucide/svelte'

  /**
   * The values a threshold may take, every five per cent.
   *
   * Coarse on purpose: the difference between 80 and 82 is not a decision
   * anybody makes deliberately, and a free-text box invites 800.
   */
  const THRESHOLD_OPTIONS = Array.from({ length: 10 }, (_, index) => {
    const value = 50 + index * 5
    return { value: String(value), label: `${value}%` }
  })

  /**
   * The sounds, plus silence.
   *
   * Silence is offered per severity rather than only as a master switch,
   * because the arrangement most people want is criticals audible and
   * warnings not — an operator who hears something every time a pod restarts
   * stops hearing any of it.
   */
  const SOUND_OPTIONS = [
    { value: SILENT, label: 'Silent', hint: 'no sound' },
    ...ALERT_SOUNDS.map((sound) => ({
      value: sound.id,
      label: sound.label,
      hint: sound.describe,
    })),
  ]

  const TIMELINE_CLUSTER_OPTIONS = TIMELINE_CLUSTER_LIMITS.map((limit) => ({
    value: String(limit),
    label: `${limit.toLocaleString()} entries`,
  }))
  const TIMELINE_OBJECT_OPTIONS = TIMELINE_OBJECT_LIMITS.map((limit) => ({
    value: String(limit),
    label: `${limit.toLocaleString()} entries`,
  }))

  interface Props {
    open: boolean
    onclose: () => void
    /** Runs a one-off refresh of the active view. */
    onrefresh: () => void
  }

  let { open, onclose, onrefresh }: Props = $props()

  const SECTIONS = [
    { id: 'refresh', label: 'Refresh', icon: RefreshCw },
    { id: 'appearance', label: 'Appearance', icon: Palette },
    { id: 'thresholds', label: 'Thresholds', icon: Gauge },
    { id: 'notifications', label: 'Notifications', icon: Bell },
    { id: 'data', label: 'Data', icon: Database },
    // Beside Data because both are about this machine's own disk: one is what
    // PodSteer writes there, the other what it reads from there.
    { id: 'kubeconfig', label: 'Kubeconfig', icon: FolderCog },
    // After Kubeconfig, which is where the contexts these are keyed by come
    // from — and not in Organise, where the read-only mark lives: that is a
    // GROUP flag guarding against this interface's own bugs, while these are
    // per-cluster facts the Go process acts on without a window.
    { id: 'clusters', label: 'Clusters', icon: Server },
    // Beside the two sections about WHICH clusters, because this is the one
    // about HOW they are reached — and it is a section rather than a line in
    // Kubeconfig because a proxy governs every outbound call PodSteer makes,
    // not only the ones a kubeconfig names.
    { id: 'network', label: 'Network', icon: Globe },
    // After Clusters because it is the other section about what PodSteer puts
    // into a cluster rather than what it keeps on this machine — and it is a
    // section at all because these three were persisted preferences reachable
    // only from the dialog that used them, so the operator who most needs them
    // (one whose clusters cannot pull from Docker Hub) met them as an
    // ImagePullBackOff rather than as a setting.
    { id: 'images', label: 'Terminal images', icon: SquareTerminal },
    // Next to Data, because both are about what leaves this machine, and
    // before Credits, which is the one section nobody browses for.
    // After Appearance because it is the other section about how the
    // application behaves under the operator's hands rather than about a
    // cluster, and before the cluster-shaped ones for the same reason.
    { id: 'keyboard', label: 'Keyboard', icon: Keyboard },
    { id: 'transfer', label: 'Export & import', icon: ArrowLeftRight },
    // About sits before Credits: it is where the version and the bug-report
    // actions live, and Credits is the long list nobody browses for.
    { id: 'about', label: 'About', icon: Info },
    { id: 'credits', label: 'Credits', icon: Scale },
  ] as const

  type SectionID = (typeof SECTIONS)[number]['id']

  let section = $state<SectionID>('refresh')

  /**
   * Whether the stored share is one of the presets.
   *
   * A tolerance rather than equality, because a third is 0.3333… and because
   * a width set by dragging lands wherever the pointer was — within a
   * percentage point of a preset is that preset as far as anybody looking at
   * the panel is concerned.
   */
  function matchesPreset(fraction: number): boolean {
    return Math.abs(preferences.detailWidthFraction - fraction) < 0.01
  }

  /** Jumps to the section an opener asked for, such as the palette's
      "Report a bug" going straight to About. */
  $effect(() => {
    if (!open) return
    const wanted = settingsDialog.requestedSection
    if (wanted && SECTIONS.some((candidate) => candidate.id === wanted)) {
      section = wanted as SectionID
      settingsDialog.requestedSection = null
    }
  })

  /** Loads the history settings the first time Settings is opened. */
  $effect(() => {
    if (open && !historySettings.loaded) void historySettings.load()
  })

  /**
   * Re-asks the platform about notifications each time Settings opens.
   *
   * Not cached for the session, unlike the history settings above: the
   * operator can revoke this application's permission in their own system
   * preferences while PodSteer is running, and a switch that kept claiming it
   * worked would be lying about the one thing it exists to control.
   */
  $effect(() => {
    if (open) void notifications.probe()
  })

  /**
   * Records the choice, and asks the OS for permission when it is turned on.
   *
   * THE REQUEST BELONGS TO THIS GESTURE. On macOS it is a visible system
   * prompt, so it has to arrive because somebody pressed On — not at startup,
   * where nobody asked, and not on the path of an actual finding, where it
   * would arrive at the worst possible moment. The preference is stored
   * either way: a denial is the operating system's answer, not the
   * operator's, and it can be granted later without them having to find this
   * switch again.
   */
  function setDesktopNotifications(enabled: boolean): void {
    preferences.setDesktopNotificationsEnabled(enabled)
    if (enabled) void notifications.authorise()
  }

  function onKeydown(event: KeyboardEvent): void {
    if (event.key !== 'Escape' || !open) return
    if (!escape?.owns()) return
    onclose()
  }


  /** Escape belongs to the innermost open layer. See $lib/escape. */
  let escape = $state<EscapeClaim | null>(null)
  $effect(() => {
    if (!open) return
    const held = escapeLayer()
    escape = held
    return () => {
      held.release()
      escape = null
    }
  })
</script>

<!--
  One screen's pair of lines, with a preview of what they do.

  A snippet rather than three copies of the same forty lines: the scopes
  differ only in which record they read and write, and three hand-maintained
  copies is how one of them quietly stops matching the others.
-->
{#snippet thresholdGroup(scope: ThresholdScope)}
  {@const lines = preferences.thresholdsFor(scope)}
  {@const meta = SCOPE_META[scope]}

  <div>
    <h4 class="text-title-small text-on-surface">{meta.name}</h4>
    <p class="mt-0.5 text-body-medium text-on-surface-variant">{meta.detail}</p>

    <!--
      Only the pod list has two honest denominators to choose between, so only
      it gets this control. A node's bar divides by allocatable and there is
      nothing else it could divide by.
    -->
    {#if scope === 'pods'}
      <div class="mt-4 rounded-xs border border-outline-variant/60 p-3">
        <p class="text-body-medium text-on-surface">What the bars measure</p>
        <p class="mt-0.5 text-body-medium text-on-surface-variant">
          Requests answer "did I reserve about the right amount", where a full bar is a success.
          Limits answer "how much headroom is left", where a full bar is the problem — and only
          that mode can mark the two lines on the track, because only then do the bar and the
          thresholds count the same thing. Either way the tooltip states both numbers.
        </p>

        <div class="mt-3 flex">
          {#each [{ id: 'requests', label: 'Requests' }, { id: 'limits', label: 'Limits' }] as mode (mode.id)}
            <button
              type="button"
              onclick={() => preferences.setPodMeasure(mode.id as PodMeasure)}
              aria-pressed={preferences.podMeasure === mode.id}
              class="state-layer h-9 flex-1 border text-label-large transition-colors
                     duration-150 ease-standard
                     {mode.id === 'requests' ? 'rounded-l-xs' : '-ml-px rounded-r-xs'}
                     {preferences.podMeasure === mode.id
                       ? 'border-transparent bg-secondary-container text-on-secondary-container'
                       : 'border-outline text-on-surface-variant'}"
            >
              {mode.label}
            </button>
          {/each}
        </div>
      </div>
    {/if}

    <!-- Each line switches off on its own. Somebody who only wants to know
         about the serious case turns the first one off and gets blue all the
         way to the second, at whatever value they chose for it. -->
    <ul class="mt-4 flex flex-col gap-3">
      {#each [{ id: 'warn', name: 'Amber', swatch: 'bg-gauge-warn', on: lines.warnEnabled, value: lines.warn }, { id: 'critical', name: 'Red', swatch: 'bg-gauge-critical', on: lines.criticalEnabled, value: lines.critical }] as line (line.id)}
        <li class="flex items-center gap-3">
          <span
            class="flex w-20 shrink-0 items-center gap-2 text-body-medium
                   {line.on ? 'text-on-surface' : 'text-on-surface-variant/50'}"
          >
            <span class="size-3 shrink-0 rounded-full {line.swatch} {line.on ? '' : 'opacity-30'}"
            ></span>
            {line.name}
          </span>

          <div class="flex shrink-0">
            {#each [true, false] as choice (choice)}
              <button
                type="button"
                onclick={() =>
                  preferences.setThresholdEnabled(scope, line.id as 'warn' | 'critical', choice)}
                aria-pressed={line.on === choice}
                aria-label="{meta.name} {line.name} threshold {choice ? 'on' : 'off'}"
                class="state-layer h-9 w-14 border text-label-large transition-colors
                       duration-150 ease-standard
                       {choice ? 'rounded-l-xs' : '-ml-px rounded-r-xs'}
                       {line.on === choice
                         ? 'border-transparent bg-secondary-container text-on-secondary-container'
                         : 'border-outline text-on-surface-variant'}"
              >
                {choice ? 'On' : 'Off'}
              </button>
            {/each}
          </div>

          <!-- Still adjustable while off, so a line can be set up before it is
               switched on rather than after. -->
          <div class="flex-1 {line.on ? '' : 'opacity-50'}">
            <Select
              label="{line.name} threshold"
              accessibleName="{meta.name} {line.name} threshold"
              value={String(line.value)}
              options={THRESHOLD_OPTIONS}
              class="w-full"
              onchange={(value) =>
                preferences.setThreshold(scope, line.id as 'warn' | 'critical', Number(value))}
            />
          </div>
        </li>
      {/each}
    </ul>

    <!-- Shown rather than described. Somebody choosing a number wants to see
         where it lands, and each scope previews its own. -->
    <div class="mt-4 flex flex-col gap-1.5">
      {#each [Math.max(5, lines.warn - 20), Math.round((lines.warn + lines.critical) / 2), Math.min(100, lines.critical + 5)] as sample (sample)}
        <div class="flex items-center gap-3">
          <GaugeTrack {scope} value={sample} label="{meta.name} example at {sample} per cent" />
          <span
            class="w-[4.5ch] shrink-0 text-right text-body-medium tabular-nums text-on-surface-variant"
          >
            {sample}%
          </span>
        </div>
      {/each}
    </div>
  </div>
{/snippet}

<svelte:window onkeydown={onKeydown} />

{#if open}
  <button
    type="button"
    aria-label="Close settings"
    tabindex="-1"
    class="fixed inset-0 z-40 cursor-default bg-scrim/40"
    onclick={onclose}
  ></button>

  <!-- Centred by `inset-0 m-auto` rather than by `-translate-1/2`. A transform
       makes the element a containing block for every `position: fixed`
       descendant, so a dropdown inside this dialog was being positioned
       against the dialog instead of against the window and landed in the
       corner. Auto margins against a full inset centre the same way and leave
       fixed positioning meaning what it says. -->
  <div
    class="fixed inset-0 z-50 m-auto flex h-[36rem] max-h-[85vh] w-[52rem] max-w-[92vw]
           overflow-hidden rounded-sm border border-outline-variant
           bg-surface-container-high shadow-level-3"
    role="dialog"
    aria-modal="true"
    use:modal
    aria-label="Settings"
  >
    <!-- Section navigation -->
    <nav
      class="flex w-52 shrink-0 flex-col gap-0.5 border-r border-outline-variant/60
             bg-surface-container p-3"
      aria-label="Settings sections"
    >
      <h2 class="px-2 pt-1 pb-3 text-title-medium text-on-surface">Settings</h2>

      {#each SECTIONS as entry (entry.id)}
        {@const Icon = entry.icon}
        <button
          type="button"
          onclick={() => (section = entry.id)}
          aria-current={section === entry.id ? 'page' : undefined}
          class="state-layer flex items-center gap-2.5 rounded-sm px-2.5 py-2 text-left
                 transition-colors duration-100
                 {section === entry.id
                   ? 'bg-primary/12 text-primary'
                   : 'text-on-surface-variant hover:bg-surface-container-high hover:text-on-surface'}"
        >
          <Icon class="size-4 shrink-0" strokeWidth={1.8} />
          <span class="text-body-medium">{entry.label}</span>
        </button>
      {/each}
    </nav>

    <!-- Section content -->
    <div class="flex min-w-0 flex-1 flex-col">
      <div class="flex items-start justify-end gap-0.5 px-4 pt-3">
        <HelpButton topic="settings" about="Settings" />
        <button
          type="button"
          onclick={onclose}
          aria-label="Close settings"
          class="state-layer grid size-8 place-items-center rounded-full text-on-surface-variant
                 transition-colors duration-100 hover:bg-surface-container hover:text-on-surface"
        >
          <X class="size-4" strokeWidth={2} />
        </button>
      </div>

      <!-- Credits scrolls its own list, so the pane must not add a second
           scrollbar around it. -->
      <div
        class="min-h-0 flex-1 px-6 pb-6 {section === 'credits' ? 'overflow-hidden' : 'overflow-y-auto'}"
      >
        {#if section === 'refresh'}
          <section>
            <h3 class="text-title-medium text-on-surface">Refresh</h3>
            <p class="mt-0.5 text-body-medium text-on-surface-variant">
              How often the open view re-reads the cluster.
            </p>

            <!-- The role is stated because the heading above is the group's
                 only label, and a heading is attached to nothing: without it
                 the options are announced as loose radios with no name for
                 what they are choosing between. -->
            <div class="mt-4 flex flex-col gap-1.5" role="radiogroup" aria-label="Refresh interval">
              {#each REFRESH_INTERVALS as interval (interval.value)}
                <Radio
                  name="refresh-interval"
                  value={interval.value}
                  checked={preferences.effectiveIntervalMs === interval.value}
                  onchange={() => preferences.setRefreshInterval(interval.value)}
                >
                  {interval.label}
                </Radio>
              {/each}
            </div>

            <div class="mt-5 flex items-center gap-3">
              <Button variant="tonal" onclick={onrefresh}>Refresh now</Button>
              <span class="text-body-medium text-on-surface-variant">
                or press {shortcut('refresh').keys} at any time
              </span>
            </div>

            <h3 class="mt-8 text-title-medium text-on-surface">
              Keep refreshing while the window is hidden
            </h3>
            <p class="mt-0.5 text-body-medium text-on-surface-variant">
              Keeps refreshing and sampling usage at full rate while PodSteer is minimised,
              behind other windows or behind a locked screen, so the metrics have no gaps.
              Off lets your operating system slow PodSteer down when you are not looking,
              which saves battery. It never keeps the computer itself awake: a closed lid
              still pauses everything, and refreshing resumes as soon as it wakes.
            </p>
            <div class="mt-3 flex gap-2" role="group" aria-label="Keep refreshing while the window is hidden">
              {#each [true, false] as choice (choice)}
                <button
                  type="button"
                  onclick={() => preferences.setBackgroundRefreshEnabled(choice)}
                  aria-pressed={preferences.backgroundRefreshEnabled === choice}
                  class="state-layer h-9 min-w-24 rounded-xs border px-4 text-label-large
                         transition-colors duration-150 ease-standard
                         {preferences.backgroundRefreshEnabled === choice
                           ? 'border-transparent bg-secondary-container text-on-secondary-container'
                           : 'border-outline text-on-surface-variant'}"
                >
                  {choice ? 'On' : 'Off'}
                </button>
              {/each}
            </div>
          </section>
        {:else if section === 'appearance'}
          <section class="flex flex-col gap-6">
            <div>
              <h3 class="text-title-medium text-on-surface">Theme</h3>
              <p class="mt-0.5 text-body-medium text-on-surface-variant">
                System follows your desktop's own light and dark setting, and changes with it.
              </p>

              <div class="mt-3 flex gap-2">
                {#each THEME_PREFERENCES as choice (choice)}
                  <button
                    type="button"
                    onclick={() => preferences.setTheme(choice)}
                    aria-pressed={preferences.themePreference === choice}
                    class="state-layer h-9 min-w-24 rounded-xs border px-4 text-label-large
                           transition-colors duration-150 ease-standard
                           {preferences.themePreference === choice
                             ? 'border-transparent bg-secondary-container text-on-secondary-container'
                             : 'border-outline text-on-surface-variant'}"
                  >
                    {THEME_LABELS[choice]}
                  </button>
                {/each}
              </div>

              {#if preferences.themePreference === 'system'}
                <p class="mt-2 text-body-medium text-on-surface-variant">
                  Currently {preferences.resolvedTheme}.
                </p>
              {/if}
            </div>

            <div class="border-t border-outline-variant pt-5">
              <h3 class="text-title-medium text-on-surface">Zoom</h3>
              <p class="mt-0.5 text-body-medium text-on-surface-variant">
                Scales the whole window, one step of 20% at a time. 100% is the size it was
                designed at.
                {shortcut('zoom-in').keys} larger, {shortcut('zoom-out').keys} smaller,
                {shortcut('zoom-reset').keys} back to 100%.
              </p>

              <div class="mt-3 flex items-center gap-2" role="group" aria-label="Zoom">
                <button
                  type="button"
                  onclick={() => preferences.zoomOut()}
                  disabled={preferences.uiZoomLevel <= MIN_UI_ZOOM_LEVEL}
                  aria-label="Zoom out"
                  title={shortcut('zoom-out').keys}
                  class="state-layer h-9 min-w-12 rounded-xs border border-outline px-3 text-label-large
                         text-on-surface-variant transition-colors duration-150 ease-standard
                         disabled:pointer-events-none disabled:opacity-40"
                >
                  −
                </button>
                <span class="min-w-14 text-center text-label-large text-on-surface tabular-nums">
                  {uiZoomPercent(preferences.uiZoomLevel)}%
                </span>
                <button
                  type="button"
                  onclick={() => preferences.zoomIn()}
                  disabled={preferences.uiZoomLevel >= MAX_UI_ZOOM_LEVEL}
                  aria-label="Zoom in"
                  title={shortcut('zoom-in').keys}
                  class="state-layer h-9 min-w-12 rounded-xs border border-outline px-3 text-label-large
                         text-on-surface-variant transition-colors duration-150 ease-standard
                         disabled:pointer-events-none disabled:opacity-40"
                >
                  +
                </button>
                <button
                  type="button"
                  onclick={() => preferences.resetUiZoom()}
                  disabled={preferences.uiZoomLevel === 0}
                  aria-label="Reset zoom"
                  title={shortcut('zoom-reset').keys}
                  class="state-layer h-9 rounded-xs border border-outline px-3 text-label-large
                         text-on-surface-variant transition-colors duration-150 ease-standard
                         disabled:pointer-events-none disabled:opacity-40"
                >
                  100%
                </button>
              </div>
            </div>

            <div class="border-t border-outline-variant pt-5">
              <h3 class="text-title-medium text-on-surface">Rows per page</h3>
              <p class="mt-0.5 text-body-medium text-on-surface-variant">
                Applies to every resource table.
              </p>

              <div class="mt-3 flex gap-2">
                {#each PAGE_SIZES as size (size)}
                  <button
                    type="button"
                    onclick={() => preferences.setPageSize(size as PageSize)}
                    class="state-layer h-8 min-w-12 rounded-xs border px-3 text-label-large
                           transition-colors duration-150 ease-standard
                           {preferences.pageSize === size
                             ? 'border-transparent bg-secondary-container text-on-secondary-container'
                             : 'border-outline text-on-surface-variant'}"
                  >
                    {size}
                  </button>
                {/each}
              </div>
            </div>

            <div class="border-t border-outline-variant pt-5">
              <h3 class="text-title-medium text-on-surface">Detail panel width</h3>
              <p class="mt-0.5 text-body-medium text-on-surface-variant">
                How much of the window the panel covers when an object is opened. Narrower
                leaves more of the list readable behind it. A share rather than a size, so
                it means the same on any screen — and the panel's own left edge can be
                dragged to anything between, which is what these three set.
              </p>
              <p class="mt-1 text-body-medium text-on-surface-variant">
                The divider between a section's two columns drags too, and moves every
                section at once. Double-click either edge to put it back.
              </p>

              <div class="mt-3 flex gap-2">
                {#each DETAIL_WIDTHS as choice (choice.id)}
                  <button
                    type="button"
                    onclick={() => preferences.setDetailWidth(choice.fraction)}
                    aria-pressed={matchesPreset(choice.fraction)}
                    title={choice.detail}
                    class="state-layer h-9 min-w-24 rounded-xs border px-4 text-label-large
                           transition-colors duration-150 ease-standard
                           {matchesPreset(choice.fraction)
                             ? 'border-transparent bg-secondary-container text-on-secondary-container'
                             : 'border-outline text-on-surface-variant'}"
                  >
                    {choice.label}
                  </button>
                {/each}
              </div>

              <!-- A dragged width lands between the presets, and none of them
                   then reads as pressed. Saying what it currently is beats
                   three unlit buttons, which look like the setting is unset. -->
              {#if !DETAIL_WIDTHS.some((choice) => matchesPreset(choice.fraction))}
                <p class="mt-2 text-body-medium text-on-surface-variant">
                  Currently {Math.round(preferences.detailWidthFraction * 100)}% of the
                  window, set by dragging the panel's edge.
                </p>
              {/if}

              <!-- The clamp said out loud, because it is why a small window
                   may not visibly change when this does: a quarter of a narrow
                   laptop is already below the floor. -->
              <p class="mt-2 text-body-medium text-on-surface-variant">
                Clamped either way — never under {DETAIL_MIN_REM * 16}px, which is the
                narrowest that still fits a label and its value, and never over
                {DETAIL_MAX_REM * 16}px or {DETAIL_MAX_SHARE * 100}% of the window,
                whichever comes first.
              </p>
            </div>

            <div class="border-t border-outline-variant pt-5">
              <h3 class="text-title-medium text-on-surface">Sidebar</h3>
              <Checkbox
                checked={!preferences.navigatorCollapsed}
                onchange={preferences.toggleNavigator}
                class="mt-3 text-body-medium text-on-surface"
              >
                <span class="flex items-center gap-3">
                  Show the resource navigator
                  <span class="text-body-medium text-on-surface-variant"
                    >{shortcut('toggle-navigator').keys}</span
                  >
                </span>
              </Checkbox>
            </div>
          </section>
        {:else if section === 'thresholds'}
          <section class="flex flex-col gap-8">
            <div>
              <h3 class="text-title-medium text-on-surface">When a bar changes colour</h3>
              <p class="mt-0.5 text-body-medium text-on-surface-variant">
                Every bar that measures how full something is uses two lines: blue below the
                first, amber between them, red past the second. Both are marked on the track, so
                the colour is never the only way to read it.
              </p>
              <p class="mt-2 text-body-medium text-on-surface-variant">
                Each screen keeps its own pair. A number that is a useful early warning on a
                dashboard you glance at can be a distraction on a list you work in all day, and
                nothing here decides which of those you are doing. Set them all the same if that
                is what you want.
              </p>
            </div>

            {#each THRESHOLD_SCOPES as scope (scope)}
              {@render thresholdGroup(scope)}
            {/each}

            <!--
              Retained usage, here rather than under History because it is a
              different thing from the cluster trend on disk: this is held in
              memory, dies with the process, and exists only so a chart in a
              drawer opens with a shape instead of a blank frame.
            -->
            <div>
              <h4 class="text-title-small text-on-surface">Charts</h4>
              <p class="mt-0.5 text-body-medium text-on-surface-variant">
                A drawer's chart starts with whatever usage the lists have already seen.
                metrics-server cannot be asked for history — it keeps only the latest reading —
                but every refresh of a list carries usage for every row in it, and this is how
                much of that is kept rather than discarded.
              </p>

              <div class="mt-3 flex">
                {#each USAGE_WINDOWS as minutes, index (minutes)}
                  <button
                    type="button"
                    onclick={() => preferences.setUsageWindowMinutes(minutes)}
                    aria-pressed={preferences.usageWindowMinutes === minutes}
                    class="state-layer h-9 flex-1 border text-label-large transition-colors
                           duration-150 ease-standard
                           {index === 0 ? 'rounded-l-xs' : '-ml-px'}
                           {index === USAGE_WINDOWS.length - 1 ? 'rounded-r-xs' : ''}
                           {preferences.usageWindowMinutes === minutes
                             ? 'border-transparent bg-secondary-container text-on-secondary-container'
                             : 'border-outline text-on-surface-variant'}"
                  >
                    {minutes === 0 ? 'Off' : `${minutes} min`}
                  </button>
                {/each}
              </div>

              <p class="mt-1.5 text-body-medium text-on-surface-variant">
                Held in memory only, never written to disk — the recorded cluster history
                deliberately carries no object names, and a file of per-pod series would undo
                that. Off means every chart starts empty and fills as you watch.
              </p>
            </div>

            <p class="text-body-medium text-on-surface-variant">
              The two lines cannot cross: moving one past the other pushes it along rather than
              leaving a range that could never be coloured. With both off, every bar on that
              screen stays blue however full it gets.
            </p>
          </section>
        {:else if section === 'notifications'}
          <section class="flex flex-col gap-6">
            <!--
              STATED PLAINLY, INCLUDING WHAT IS SENT. This is the only thing in
              PodSteer that contacts anything but a cluster, and the project
              spent its first releases promising it never would. Somebody who
              read that promise deserves to find the reversal described here
              rather than discover it in a proxy log.
            -->
            <div>
              <h3 class="text-title-medium text-on-surface">Tell me about new versions</h3>
              <p class="mt-0.5 text-body-medium text-on-surface-variant">
                Asks GitHub once a day whether a newer PodSteer has been released, and shows a
                small badge beside Refresh when one has. It sends nothing about you — no version,
                no platform, no identifier — and the comparison happens here, on the answer.
                PodSteer never installs anything itself.
              </p>

              <!-- `flex-row-reverse` keeps the box on the right where this row
                   has always had it, WITHOUT giving up the wrapping label: a
                   second <label> nested inside one is invalid, and a bare box
                   beside a <span> would shrink the click target from the whole
                   row to sixteen pixels. Reversing the flex direction moves
                   the drawing and leaves the labelling alone. -->
              <Checkbox
                checked={preferences.updateChecksEnabled}
                disabled={!updates.permitted}
                onchange={(next) => {
                  preferences.setUpdateChecksEnabled(next)
                  // Switching it on checks now, as setUpdateChecksEnabled
                  // promises — the daily timer may be most of a day away.
                  if (next) void updates.refresh(false)
                }}
                full
                class="mt-3 flex-row-reverse"
              >
                <span class="text-body-medium text-on-surface">
                  Check for updates
                  {#if !updates.permitted}
                    <span class="ml-1 text-label-small text-on-surface-variant">
                      — turned off on this machine by PODSTEER_UPDATE_CHECK
                    </span>
                  {/if}
                </span>
              </Checkbox>

              <div class="mt-3 flex items-center gap-3">
                <button
                  type="button"
                  disabled={!preferences.updateChecksEnabled || !updates.permitted || updates.checking}
                  onclick={() => void updates.refresh(true)}
                  class="state-layer h-8 min-w-24 shrink-0 whitespace-nowrap rounded-xs border
                         border-outline px-3 text-label-large text-on-surface-variant
                         transition-colors duration-150
                         disabled:pointer-events-none disabled:opacity-40"
                >
                  <!-- nowrap + shrink-0 + a minimum width: the sentence beside
                       it is what wraps, never the label, and swapping to
                       "Checking…" must not resize the button under the
                       pointer. -->
                  {updates.checking ? 'Checking…' : 'Check now'}
                </button>

                <span class="min-w-0 flex-1 text-body-medium text-on-surface-variant/80">
                  {#if !preferences.updateChecksEnabled}
                    Nothing is sent while this is off.
                  {:else if updates.status?.state === 'available'}
                    {updates.status.latest} is available.
                  {:else if updates.status?.state === 'current'}
                    You are on the latest release.
                  {:else if updates.status?.state === 'not-comparable'}
                    <!-- The check WORKED. This build simply carries no release
                         version to compare, which is what a development build
                         is — and saying "could not reach GitHub" here, as this
                         did, reported a failure that had not happened. -->
                    This build carries no release version, so there is nothing to compare.
                  {:else if updates.status?.state === 'unknown'}
                    Could not reach GitHub — that is not a problem with your cluster.
                  {/if}
                </span>
              </div>
            </div>

            <div>
              <h3 class="text-title-medium text-on-surface">Sound on a new finding</h3>
              <p class="mt-0.5 text-body-medium text-on-surface-variant">
                Plays once when a warning or critical finding appears that was not there before.
                A problem that persists is announced once, not on every refresh, and anything
                snoozed stays silent.
              </p>

              <div class="mt-3 flex gap-2">
                {#each [true, false] as choice (choice)}
                  <button
                    type="button"
                    onclick={() => preferences.setAlertSoundsEnabled(choice)}
                    aria-pressed={preferences.alertSoundsEnabled === choice}
                    class="state-layer h-9 min-w-24 rounded-xs border px-4 text-label-large
                           transition-colors duration-150 ease-standard
                           {preferences.alertSoundsEnabled === choice
                             ? 'border-transparent bg-secondary-container text-on-secondary-container'
                             : 'border-outline text-on-surface-variant'}"
                  >
                    {choice ? 'On' : 'Off'}
                  </button>
                {/each}
              </div>

              {#if !alertPlayer.available}
                <p class="mt-2 text-body-medium text-warning">
                  This machine has no audio output PodSteer can reach, so nothing will be heard.
                </p>
              {/if}
            </div>

            <!--
              SEPARATE FROM THE SOUND, not a second checkbox under one "tell
              me" heading. A sound is over in half a second and is heard only
              by somebody at the window; a notification persists in a tray and
              is what reaches somebody who has walked away. They are wanted on
              different terms, and a machine can do one and not the other.
            -->
            <div class="border-t border-outline-variant pt-5">
              <h3 class="text-title-medium text-on-surface">Desktop notification on a critical</h3>
              <p class="mt-0.5 text-body-medium text-on-surface-variant">
                Posts one notification when a CRITICAL finding appears that was not there
                before — never for a warning, which the sound above covers, and never for
                anything snoozed. A batch arriving together is one notification naming the
                count, and one cluster posts at most one a minute. Clicking it brings PodSteer
                forward on that cluster.
              </p>
              <p class="mt-1 text-body-medium text-on-surface-variant">
                It names the cluster and the rule that fired, never a pod, node or namespace:
                your operating system keeps the notifications it has shown you, so the same
                rule applies as to anything else PodSteer writes. Do Not Disturb still decides
                whether one is put in front of you.
              </p>

              <div class="mt-3 flex gap-2">
                {#each [true, false] as choice (choice)}
                  <button
                    type="button"
                    onclick={() => setDesktopNotifications(choice)}
                    aria-pressed={preferences.desktopNotificationsEnabled === choice}
                    class="state-layer h-9 min-w-24 rounded-xs border px-4 text-label-large
                           transition-colors duration-150 ease-standard
                           {preferences.desktopNotificationsEnabled === choice
                             ? 'border-transparent bg-secondary-container text-on-secondary-container'
                             : 'border-outline text-on-surface-variant'}"
                  >
                    {choice ? 'On' : 'Off'}
                  </button>
                {/each}
              </div>

              {#if notifications.capability && !notifications.capability.supported}
                <p class="mt-2 text-body-medium text-warning">
                  This build cannot show desktop notifications, so nothing will appear.
                </p>
              {:else if preferences.desktopNotificationsEnabled && notifications.capability && !notifications.capability.authorised}
                <p class="mt-2 text-body-medium text-warning">
                  Your operating system has not granted PodSteer permission to show
                  notifications, so nothing will appear until you allow it in your system
                  settings.
                </p>
              {/if}
            </div>

            <div class="border-t border-outline-variant pt-5">
              <h3 class="text-title-medium text-on-surface">Sound per severity</h3>
              <p class="mt-0.5 text-body-medium text-on-surface-variant">
                Choosing one plays it, and what you hear here is exactly what you will hear when
                it fires. A batch arriving at once sounds once, at the worst severity in it.
              </p>

              <ul class="mt-3 flex flex-col gap-2">
                {#each ALERT_SEVERITIES as severity (severity)}
                  {@const chosen = preferences.alertSoundFor(severity)}
                  <li class="flex items-center gap-3">
                    <span class="w-20 shrink-0 text-label-large text-on-surface">
                      {SEVERITY_LABELS[severity]}
                    </span>

                    <Select
                      label="Sound for {SEVERITY_LABELS[severity].toLowerCase()} findings"
                      value={chosen}
                      options={SOUND_OPTIONS}
                      class="flex-1"
                      onchange={(id) => preferences.setAlertSound(severity, id)}
                    />

                    <!-- Hearing it again without reassigning it: the picker
                         previews on change, which is no use to somebody
                         comparing the one they already have. -->
                    <button
                      type="button"
                      onclick={() => void alertPlayer.play(chosen)}
                      disabled={chosen === SILENT}
                      aria-label="Play the {SEVERITY_LABELS[severity].toLowerCase()} sound"
                      title="Play"
                      class="state-layer flex size-8 shrink-0 items-center justify-center rounded-full
                             text-on-surface-variant transition-colors duration-100
                             hover:bg-surface-container hover:text-on-surface
                             disabled:pointer-events-none disabled:opacity-38"
                    >
                      <Play class="size-4" strokeWidth={2} />
                    </button>
                  </li>
                {/each}
              </ul>
            </div>

            <!-- Said plainly rather than discovered: an alarm somebody
                 believes is watching everything, that is watching one tab, is
                 worse than no alarm at all. -->
            <p class="border-t border-outline-variant pt-5 text-body-medium text-on-surface-variant">
              Findings are watched on the cluster whose tab is open, whichever view you are
              reading. Clusters open in other tabs are assessed when you return to them.
            </p>
          </section>

        {:else if section === 'data'}
          <section>
            <h3 class="text-title-medium text-on-surface">Local history</h3>
            <p class="mt-0.5 text-body-medium leading-relaxed text-on-surface-variant">
              Kubernetes reports only the present, so PodSteer samples each connected cluster
              while it is open and keeps the result on this machine. That is what the dashboard
              charts plot — it covers the time the application has been running, not the whole
              life of the cluster.
            </p>

            <h4 class="mt-4 text-label-large uppercase tracking-wider text-on-surface-variant">
              Keep for
            </h4>
            <div class="mt-2 flex flex-col gap-1.5" role="radiogroup" aria-label="Keep history for">
              {#each RETENTION_OPTIONS as option (option.days)}
                <Radio
                  name="retention"
                  value={option.days}
                  align="start"
                  checked={historySettings.days === option.days}
                  onchange={() => void historySettings.setRetention(option.days)}
                >
                  <span class="flex flex-col">
                    <span class="text-body-medium text-on-surface">{option.label}</span>
                    <span class="text-body-medium text-on-surface-variant">{option.hint}</span>
                  </span>
                </Radio>
              {/each}
            </div>

            <!-- Cadence. Disabled when nothing is recorded, because how often
                 to take a sample is not a question when none are taken. -->
            <h4
              class="mt-6 text-label-large uppercase tracking-wider
                     {historySettings.days === 0 ? 'text-on-surface-variant/40' : 'text-on-surface-variant'}"
            >
              Sample every
            </h4>
            <div
              class="mt-2 flex flex-col gap-1.5"
              class:opacity-50={historySettings.days === 0}
              role="radiogroup"
              aria-label="Sample every"
            >
              {#each SAMPLING_INTERVALS as option (option.seconds)}
                <Radio
                  name="sampling-interval"
                  value={option.seconds}
                  align="start"
                  disabled={historySettings.days === 0}
                  checked={historySettings.intervalSeconds === option.seconds}
                  onchange={() => void historySettings.setInterval(option.seconds)}
                >
                  <span class="flex flex-col">
                    <span class="text-body-medium text-on-surface">{option.label}</span>
                    <span class="text-body-medium text-on-surface-variant">{option.hint}</span>
                  </span>
                </Radio>
              {/each}
            </div>

            <p class="mt-5 rounded-sm border border-outline-variant/50 bg-surface-container px-3 py-2
                      text-body-medium leading-relaxed text-on-surface-variant">
              Samples are capacity figures only — no object names, no logs, no manifests. They are
              written to your own configuration directory and are never sent anywhere. Choosing
              <span class="text-on-surface">Don't record</span> erases what has already been kept.
            </p>
          </section>

          <!-- The timeline's two caps. Lowering one trims what is held at
               once rather than at the next event, which on a quiet cluster
               could be a long time coming. -->
          <section class="mt-8">
            <h3 class="text-title-medium text-on-surface">Session timeline</h3>
            <p class="mt-0.5 text-body-medium leading-relaxed text-on-surface-variant">
              What happened while a cluster's tab was open: its events, findings appearing and
              clearing, and the changes PodSteer made. It is held in memory only and goes when the
              tab closes. Past these limits the oldest entries make room for new ones.
            </p>

            <div class="mt-4 grid gap-4 sm:grid-cols-2">
              <div>
                <h4 class="text-label-large uppercase tracking-wider text-on-surface-variant">
                  Per cluster
                </h4>
                <Select
                  label="Timeline entries per cluster"
                  value={String(preferences.timelineClusterLimit)}
                  options={TIMELINE_CLUSTER_OPTIONS}
                  class="mt-2 w-full"
                  onchange={(value) => {
                    preferences.setTimelineClusterLimit(Number(value) as TimelineClusterLimit)
                    timeline.enforceLimits()
                  }}
                />
                <p class="mt-1 text-body-medium text-on-surface-variant">
                  Default 2,000 — a few hours of a busy cluster, about a quarter of a megabyte.
                </p>
              </div>
              <div>
                <h4 class="text-label-large uppercase tracking-wider text-on-surface-variant">
                  Per object
                </h4>
                <Select
                  label="Timeline entries per object"
                  value={String(preferences.timelineObjectLimit)}
                  options={TIMELINE_OBJECT_OPTIONS}
                  class="mt-2 w-full"
                  onchange={(value) => {
                    preferences.setTimelineObjectLimit(Number(value) as TimelineObjectLimit)
                    timeline.enforceLimits()
                  }}
                />
                <p class="mt-1 text-body-medium text-on-surface-variant">
                  Default 200 — so one crash-looping pod cannot crowd out everything else.
                </p>
              </div>
            </div>
          </section>
        {:else if section === 'kubeconfig'}
          <KubeconfigSources />
        {:else if section === 'clusters'}
          <ClusterSettingsPane />
        {:else if section === 'network'}
          <ProxyPane
            canWrite={kubeconfigSources.settingsState?.writable ?? true}
            readOnlyReason={kubeconfigSources.settingsState?.notice ?? ''}
          />
        {:else if section === 'images'}
          <TerminalImagesPane />
        {:else if section === 'keyboard'}
          <ShortcutSettings />
        {:else if section === 'transfer'}
          <SettingsTransfer />
        {:else if section === 'about'}
          <AboutPane />
        {:else}
          <CreditsPane />
        {/if}
      </div>
    </div>
  </div>
{/if}
