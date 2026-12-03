<!--
  Application shell: the cluster tab bar, then whichever tab is in front.

  Routing is still a conditional rather than a router — the app has exactly two
  states, picker or workspace, and the tab bar carries the navigation a router
  would otherwise provide. It earns its place once views become linkable.
-->
<script lang="ts">
  import ClusterTabs from '$lib/components/ClusterTabs.svelte'
  import CommandPalette from '$lib/components/CommandPalette.svelte'
  import ShortcutSheet from '$lib/components/ShortcutSheet.svelte'
  import HelpPanel from '$lib/components/HelpPanel.svelte'
  import Splash from '$lib/components/Splash.svelte'
  import StatusBar from '$lib/components/StatusBar.svelte'
  import NoticeHost from '$lib/components/NoticeHost.svelte'
  import ClusterView from '$pages/ClusterView.svelte'
  import ClusterWorkspace from '$pages/ClusterWorkspace.svelte'
  import { HEARTBEAT_INTERVAL_MS, workspace } from '$stores/workspace.svelte'
  import { preferences } from '$stores/preferences.svelte'
  import { windowState } from '$stores/windowState.svelte'
  import { loadAppInfo } from '$stores/system.svelte'
  import { updates } from '$stores/updates.svelte'
  import { alertPlayer } from '$stores/alerts.svelte'
  import { notifications } from '$stores/notifications.svelte'
  import { onNotificationActivated, setBackgroundRefresh } from '$lib/api/client'
  import { OVERVIEW_KIND_ID } from '$stores/session.svelte'
  import { forwards } from '$stores/forwards.svelte'
  import { nodeShells } from '$stores/nodeShells.svelte'
  import { clusterShells } from '$stores/clusterShells.svelte'
  import { shortcutSheet } from '$stores/shortcutSheet.svelte'
  import { palette } from '$stores/palette.svelte'
  import { isTypingTarget } from '$lib/shortcuts'
  import { shortcut } from '$stores/shortcuts.svelte'
  import { setWindowZoom } from '$lib/api/client'
  import { uiZoomFactor } from '$lib/uiZoom'

  /**
   * The shortest time the splash stays up. Initialisation is faster than this
   * on most machines, and appearing for a single frame reads as a fault, not
   * as branding.
   */
  const MIN_SPLASH_MS = 900

  /** False until the workspace has initialised and the splash has been seen. */
  let booted = $state(false)

  // Discover clusters once when the shell mounts, and release every tab's
  // timer and the event subscription when it goes away.
  $effect(() => {
    // The window's own state is polled from here rather than from the store's
    // constructor, so importing a module never opens a socket — see
    // windowState.start.
    windowState.start()
    void loadAppInfo()
    // Ask what is already forwarded. Nothing survives a restart of the
    // application — every forward is a goroutine in this process — but a
    // window reopened over a running backend, or a hot reload in development,
    // would otherwise show a Forward button for a port that is already open.
    void forwards.refresh()
    const unwatchForwards = forwards.watch()
    // Node shells the same way, and for the same reason: a window reopened over
    // a running backend must show what is still running so it can be stopped.
    void nodeShells.refresh()
    const unwatchNodeShells = nodeShells.watch()
    // In-cluster shells beside them, for the same reason: a window reopened
    // over a running backend must show every pod PodSteer still owns so it
    // can be stopped, whether or not this window is the one that opened it.
    void clusterShells.refresh()
    const unwatchClusterShells = clusterShells.watch()
    // Audio output is only allowed to start from a user gesture, and a context
    // created before one exists stays suspended for the life of the process.
    // Arming here means the first click or keypress of the session wakes it,
    // so an alert never arrives to find the speaker asleep.
    alertPlayer.arm()
    // What the platform will do about desktop notifications, asked once so
    // the first critical finding of a session does not have to wait on a
    // round trip to find out. It asks for no permission — that happens when
    // the operator turns the preference on, because on macOS it is a visible
    // system prompt.
    void notifications.probe()
    // Clicking one raises the window in Go, before this fires; what is left
    // here is going to the place the finding is. The tab first and then its
    // overview, which is the same order workspace.openInCluster uses and for
    // the same reason: a session that has never been shown is not loaded
    // until it is focused.
    const unwatchNotifications = onNotificationActivated((event) => {
      if (event.clusterId === '') return
      void (async () => {
        await workspace.focus(event.clusterId)
        const session = workspace.sessions.find((entry) => entry.cluster.id === event.clusterId)
        await session?.selectKind(OVERVIEW_KIND_ID)
      })()
    })
    // The update check, on its own delay and off the startup path entirely.
    // Nothing here waits for it, and it does nothing at all when the operator
    // has switched it off — see updates.svelte.ts.
    updates.start()
    const minimum = new Promise((resolve) => setTimeout(resolve, MIN_SPLASH_MS))
    // .catch AS WELL, because there was none: a rejection anywhere in
    // initialise left the splash screen up for ever with nothing on it. A
    // failed start must still reach the application — whatever went wrong is
    // reported there, where somebody can read it.
    void Promise.all([workspace.initialise(), minimum])
      .catch((cause) => {
        console.error('Failed to initialise the workspace:', cause)
      })
      .finally(() => {
        booted = true
      })
    return () => {
      unwatchForwards()
      unwatchNodeShells()
      unwatchClusterShells()
      unwatchNotifications()
      updates.stop()
      workspace.dispose()
    }
  })

  /**
   * Shortcuts that belong to the WINDOW rather than to a tab.
   *
   * Here rather than in ClusterWorkspace, which is where ⌘B, ⌘R and ⌘K live:
   * those act on the cluster in front, so they are unmounted on the picker and
   * should be. Moving between tabs has to work from the picker too, or the one
   * tab you cannot leave by keyboard is the one you start on.
   *
   * Every combo below is matched against $lib/shortcuts rather than a literal
   * key check, so this handler and ShortcutSheet.svelte can never disagree
   * about what ⌘] does or how it is spelled on this platform.
   *
   * ⌘] / ⌘[ move between tabs, the picker counting as the first.
   * ⌘1…9 jumps straight to the Nth open cluster tab.
   * ⌘N goes to the picker, which is where a new cluster is opened from.
   * ⌘/ opens the shortcut sheet, and so does a bare "?" — but only when focus
   * is not inside a text field, or typing a literal question mark into the
   * search box or the YAML editor would pop it open instead.
   * ⌘⇧P / ⌘P opens the command palette — also global, for the same reason:
   * jumping to another kind, cluster or object cannot depend on which tab
   * happens to be in front when the operator reaches for it.
   * ⌘= / ⌘- / ⌘0 scale the window. Those are handled on the way down, in
   * onZoomKey, because a terminal or the YAML editor stops the key before a
   * bubble listener ever sees it — and zoom has to work from inside them.
   */
  function onKeydown(event: KeyboardEvent): void {
    if (shortcut('command-palette').matches(event)) {
      event.preventDefault()
      palette.show()
      return
    }
    if (shortcut('next-tab').matches(event)) {
      event.preventDefault()
      workspace.cycleTab(1)
      return
    }
    if (shortcut('previous-tab').matches(event)) {
      event.preventDefault()
      workspace.cycleTab(-1)
      return
    }
    // Not while typing: ⌘⇧← and ⌘⇧→ select to the start or end of a line in
    // every text field, and a search box that moved a tab instead would be
    // taking a key the operator was using.
    if (!isTypingTarget(event.target)) {
      if (shortcut('move-tab-left').matches(event)) {
        event.preventDefault()
        workspace.moveActiveTab(-1)
        return
      }
      if (shortcut('move-tab-right').matches(event)) {
        event.preventDefault()
        workspace.moveActiveTab(1)
        return
      }
    }
    if (shortcut('switch-tab').matches(event)) {
      event.preventDefault()
      const target = workspace.sessions[Number(event.key) - 1]
      if (target) void workspace.focus(target.cluster.id)
      return
    }
    if (shortcut('new-cluster').matches(event)) {
      event.preventDefault()
      workspace.showPicker()
      return
    }
    if (
      shortcut('shortcut-sheet').matches(event) ||
      (event.key === '?' && !isTypingTarget(event.target))
    ) {
      event.preventDefault()
      shortcutSheet.show()
    }
  }

  /**
   * Scales the window, on the way down.
   *
   * Capture rather than bubble: xterm and the YAML editor take the keystroke
   * at the target and stop it, and a zoom shortcut that only worked when
   * focus happened to be on the chrome would not be the one VS Code trains.
   * Stopping it here also keeps a focused topology map from treating ⌘= as
   * its own zoom.
   */
  function onZoomKey(event: KeyboardEvent): void {
    const zoomIn = shortcut('zoom-in').matches(event)
    const zoomOut = shortcut('zoom-out').matches(event)
    const zoomReset = shortcut('zoom-reset').matches(event)
    if (!zoomIn && !zoomOut && !zoomReset) return

    event.preventDefault()
    event.stopPropagation()
    if (zoomIn) preferences.zoomIn()
    else if (zoomOut) preferences.zoomOut()
    else preferences.resetUiZoom()
  }

  /**
   * Carries the stored zoom out to the webview.
   *
   * The level lives in preferences, with the theme. Applying it does not:
   * page zoom is a property of the window, and only Go can set it. A failure
   * is logged, not raised — the worst it costs is the window staying at the
   * size it already is until the next step.
   */
  $effect(() => {
    const factor = uiZoomFactor(preferences.uiZoomLevel)
    setWindowZoom(factor).catch((cause: unknown) => {
      console.warn('[podsteer] could not apply window zoom', cause)
    })
  })

  /**
   * The heartbeat for the tabs that are not in front.
   *
   * HERE RATHER THAN IN ClusterWorkspace, which is the whole point: that
   * component is mounted for one session at a time and takes its refresh
   * timer with it, so anything living there can only ever ask about the tab
   * somebody is already looking at. This outlives every tab switch.
   *
   * Off when refresh is manual — see Workspace.startHeartbeat.
   */
  $effect(() => {
    workspace.startHeartbeat(
      preferences.effectiveIntervalMs === 0 ? 0 : HEARTBEAT_INTERVAL_MS,
    )
    return () => workspace.stopHeartbeat()
  })

  /**
   * Carries out "Keep refreshing while the window is hidden": on boot, which
   * is how a stored Off reaches Go (it starts On, the default), and on every
   * change. A failure is logged, not raised — the worst it costs is the
   * platform's default throttling.
   */
  $effect(() => {
    const enabled = preferences.backgroundRefreshEnabled
    setBackgroundRefresh(enabled).catch((cause: unknown) => {
      console.warn('[podsteer] could not apply background refresh', cause)
    })
  })

  /**
   * Brings a dead poll back the moment somebody returns to the window.
   *
   * Timers are not enough on their own: a laptop closed overnight came back
   * with the 10s refresh no longer firing at all, and nothing a timer drives
   * can notice that a timer stopped. These signals come from the window and
   * the operator instead. Each is one comparison when the poll is healthy —
   * see Workspace.resume.
   */
  $effect(() => {
    const interval = preferences.effectiveIntervalMs
    if (interval === 0) return
    const resume = () => workspace.resume(interval)
    const onVisibility = () => {
      if (document.visibilityState === 'visible') resume()
    }
    const options = { capture: true, passive: true }
    document.addEventListener('visibilitychange', onVisibility)
    window.addEventListener('focus', resume)
    window.addEventListener('pageshow', resume)
    window.addEventListener('online', resume)
    window.addEventListener('pointerdown', resume, options)
    window.addEventListener('keydown', resume, options)
    return () => {
      document.removeEventListener('visibilitychange', onVisibility)
      window.removeEventListener('focus', resume)
      window.removeEventListener('pageshow', resume)
      window.removeEventListener('online', resume)
      window.removeEventListener('pointerdown', resume, options)
      window.removeEventListener('keydown', resume, options)
    }
  })

</script>

<svelte:window onkeydown={onKeydown} onkeydowncapture={onZoomKey} />

<div class="flex h-screen flex-col overflow-hidden bg-surface">
  <ClusterTabs />

  <main class="flex min-h-0 flex-1 flex-col overflow-hidden">
    {#if workspace.active}
      <!--
        Keyed on the cluster id so switching tabs remounts the workspace. That
        is what moves the auto-refresh timer with the tab and guarantees no
        state — a search term, a scroll position, an open drawer — leaks from
        one cluster's view into another's.
      -->
      {#key workspace.active.cluster.id}
        <ClusterWorkspace session={workspace.active} />
      {/key}
    {:else}
      <div class="min-h-0 flex-1 overflow-auto">
        <ClusterView />
      </div>
    {/if}
  </main>

  <StatusBar />
  <NoticeHost />

  <!--
    Rendered last so it covers the chrome while booting; it fades itself out
    (transition:fade) once booted flips and Svelte unmounts it.
  -->
  {#if !booted}
    <Splash />
  {/if}
</div>

<ShortcutSheet open={shortcutSheet.open} onclose={shortcutSheet.hide} />
<CommandPalette open={palette.open} onclose={palette.hide} />

<!-- Mounted once, driven by $stores/help: every (?) in the application opens
     THIS panel with a different topic in it. Last, so it is the outermost
     layer — it opens over a dialog, never under one. -->
<HelpPanel />
