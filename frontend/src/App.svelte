<script>
  import { onMount } from 'svelte';
  import GameIcon from './components/GameIcon.svelte';
  import Bridge from './components/Bridge.svelte';
  import Contracts from './components/Contracts.svelte';
  import Station from './components/Station.svelte';
  import Codex from './components/Codex.svelte';
  import ironIcon from './assets/icons/iron_ore.jpg';
  import titaniumIcon from './assets/icons/titanium_ore.jpg';

  let view = $state(''); // 'bridge' | 'contracts' | 'station' | 'codex'
  let data = $state(null);
  let dismissedAlert = $state('');
  let showDockConfirm = $state(false);

  const shipPosition = $derived(data?.state?.Docked ? 'station' : 'bridge');

  async function fetchState() {
    const res = await fetch('/api/state');
    const next = await res.json();
    data = next;
    if (!view) {
      view = next.state.Docked ? 'station' : 'bridge';
    }
  }

  async function act(action, extra = {}) {
    const res = await fetch('/api/action', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ action, ...extra })
    });
    data = await res.json();
  }

  async function goToBridge() {
    if (data?.state?.Docked) {
      await act('undock');
    }
    view = 'bridge';
  }

  function openStation() {
    if (data?.state?.Docked) {
      view = 'station';
      return;
    }
    showDockConfirm = true;
  }

  async function confirmDock() {
    showDockConfirm = false;
    await act('arrive');
    view = 'station';
  }

  onMount(() => {
    fetchState();
    const id = setInterval(fetchState, 500);
    return () => clearInterval(id);
  });

  const titles = {
    bridge: 'Mining Bridge',
    contracts: 'Corporate Contracts',
    station: 'Orbital Station',
    codex: 'Field Guide & Codex'
  };

  function statusBadge(d) {
    const ship = d.state.Ship;
    const t = d.state.Target;
    if (ship.Hull <= 0) return { text: 'HULL CRITICAL', cls: 'bg-red' };
    if (ship.Overheated) return { text: 'OVERHEAT!', cls: 'bg-red' };
    if (d.state.MiningMode === 'overcharge') return { text: 'OVERCHARGING', cls: 'bg-red' };
    if (d.state.MiningMode === 'standard') return { text: 'MINING', cls: 'bg-green' };
    if (ship.Fuel < d.constants.scanFuelCost) return { text: 'OUT OF FUEL', cls: 'bg-red' };
    if (d.cargoFree === 0) return { text: 'CARGO FULL', cls: 'bg-red' };
    if (t.RemainingMass === 0) return { text: 'DEPLETED', cls: 'bg-amber' };
    return { text: 'ONLINE', cls: 'bg-green' };
  }
</script>

{#if data}
  {@const ship = data.state.Ship}
  {@const badge = statusBadge(data)}

  <div class="navbar">
    <div class="nav-inner">
      <div class="nav-links">
        <span class="brand">ASTR-0</span>
        <button class="nav-tab" class:active={view === 'bridge'} onclick={goToBridge}>
          <span class="ilbl"><GameIcon name="laser" size={14} /> Bridge</span>
        </button>
        <button class="nav-tab" class:active={view === 'contracts'} onclick={() => (view = 'contracts')}>
          <span class="ilbl"><GameIcon name="cleared" size={14} /> Contracts</span>
        </button>
        <button class="nav-tab" class:active={view === 'station'} onclick={openStation}>
          <span class="ilbl"><GameIcon name="dock" size={14} /> Orbital Station</span>
        </button>
        <button class="nav-tab" class:active={view === 'codex'} onclick={() => (view = 'codex')}>
          <span class="ilbl"><GameIcon name="codex" size={14} /> Field Guide</span>
        </button>
      </div>
      <div class="nav-right">
        <span class="c-muted">Sector: <strong style="color:#fff">{data.state.SectorName}</strong></span>
        <span class="status-pill {badge.cls}">{badge.text}</span>
      </div>
    </div>
  </div>

  <div class="subbar">
    <div class="subbar-inner">
      <span>Frontier Mining Rig &nbsp;&raquo;&nbsp; <strong style="color:#ddd">{titles[view]}</strong></span>
      <span>Drill: <strong class="c-gold">Lv.{ship.DrillLevel} ({data.drillPower}t/pulse)</strong> &nbsp;|&nbsp; Cooling: <strong class="c-gold">-{data.coolingRate}%/tick</strong></span>
    </div>
  </div>

  <div class="shell">
    <aside class="sidebar">
      <div class="box">
        <div class="box-hdr"><span>Rig Summary</span></div>
        <div class="box-body">
          <div class="info-line"><span class="c-muted ilbl"><GameIcon name="credits" size={14} /> Credits:</span><span class="c-green">{ship.Credits} cr</span></div>
          {#if ship.Debt > 0}
            <div class="info-line"><span class="c-red ilbl"><GameIcon name="alert" size={14} /> Bank Debt:</span><span class="c-red">{ship.Debt} cr ({ship.DebtDocksLeft}d)</span></div>
          {/if}
          <div class="info-line"><span class="c-muted ilbl"><GameIcon name="cargo" size={14} /> Cargo Value:</span><span class="c-gold">{data.cargoValue} cr</span></div>
          <div class="info-line"><span class="c-muted ilbl"><GameIcon name="extracted" size={14} /> Extracted:</span><span>{data.state.TotalMined}t</span></div>
          <div class="info-line"><span class="c-muted ilbl"><GameIcon name="cleared" size={14} /> Cleared:</span><span>{data.state.AsteroidsCleared}</span></div>
        </div>
      </div>

      <div class="box">
        <div class="box-hdr"><span>Vitals</span></div>
        <div class="box-body">
          <div class="stat-bar">
            <div class="stat-lbl"><span class="ilbl"><GameIcon name="fuel" size={14} /> Fuel</span><span>{ship.Fuel}/{ship.MaxFuel}</span></div>
            <div class="track"><div class="fill" style="background:{ship.Fuel <= 20 ? 'var(--red)' : 'var(--green)'};width:{(ship.Fuel / ship.MaxFuel) * 100}%"></div></div>
          </div>
          <div class="stat-bar">
            <div class="stat-lbl"><span class="ilbl"><GameIcon name="heat" size={14} /> Drill Heat</span><span>{ship.Overheated ? `LOCKED (${ship.Heat}%)` : `${ship.Heat}%`}</span></div>
            <div class="track"><div class="fill" style="background:{ship.Overheated || ship.Heat >= 75 ? 'var(--red)' : ship.Heat >= 45 ? 'var(--gold)' : 'var(--blue)'};width:{(ship.Heat / ship.MaxHeat) * 100}%"></div></div>
          </div>
          <div class="stat-bar">
            <div class="stat-lbl"><span class="ilbl"><GameIcon name="hull" size={14} /> Hull</span><span>{ship.Hull}/{ship.MaxHull}</span></div>
            <div class="track"><div class="fill" style="background:{ship.Hull <= 30 ? 'var(--red)' : 'var(--green)'};width:{(ship.Hull / ship.MaxHull) * 100}%"></div></div>
          </div>
          <div class="stat-bar">
            <div class="stat-lbl"><span class="ilbl"><GameIcon name="cargo" size={14} /> Cargo Hold</span><span>{data.cargoUsed}/{ship.CargoCapacity}t</span></div>
            <div class="track"><div class="fill" style="background:var(--gold);width:{(data.cargoUsed / ship.CargoCapacity) * 100}%"></div></div>
          </div>
        </div>
      </div>

      <div class="box">
        <div class="box-hdr"><span>Ore Manifest</span></div>
        <table>
          <tbody>
            <tr>
              <td>
                <span class="ilbl">
                  <img class="slot-sm" src={ironIcon} alt="Iron" />
                  <span>Iron <span class="c-muted">({data.ores.Iron.BaseValue}cr)</span></span>
                </span>
              </td>
              <td class="num">{ship.Cargo.Iron || 0}t</td>
            </tr>
            <tr>
              <td class="c-blue">
                <span class="ilbl">
                  <img class="slot-sm" src={titaniumIcon} alt="Titanium" />
                  <span>Titanium <span class="c-muted">({data.ores.Titanium.BaseValue}cr)</span></span>
                </span>
              </td>
              <td class="num">{ship.Cargo.Titanium || 0}t</td>
            </tr>
          </tbody>
        </table>
      </div>
    </aside>

    <main class="main-col">
      {#if view === 'bridge'}
        <Bridge {data} {act} {openStation} openContracts={() => (view = 'contracts')} {dismissedAlert} onDismissAlert={(key) => (dismissedAlert = key)} />
      {:else if view === 'contracts'}
        <Contracts {data} {act} onBack={() => (view = shipPosition)} />
      {:else if view === 'station'}
        <Station {data} {act} onUndock={goToBridge} />
      {:else}
        <Codex {data} onClose={() => (view = shipPosition)} />
      {/if}
    </main>
  </div>

  {#if showDockConfirm}
    {@const lowFuel = ship.Fuel < data.constants.dockFuelCost}
    <div class="confirm-overlay" role="dialog" aria-modal="true">
      <div class="box confirm-box">
        <div class="box-hdr">
          <span class="ilbl"><GameIcon name="dock" size={15} /> Confirm Orbital Docking</span>
        </div>
        <div class="box-body" style="display:flex;flex-direction:column;gap:12px">
          {#if lowFuel}
            <div class="c-red" style="font-size:13px">
              Low Fuel ({ship.Fuel}/{ship.MaxFuel})! Docking now will trigger an Emergency Tow (up to {data.constants.emergencyTowFee} cr, +15 fuel, and 30% cargo impounded).
            </div>
          {:else}
            <div style="font-size:13px">
              Flying back to Orbital Station will burn <strong class="c-gold">{data.constants.dockFuelCost} Fuel</strong> ({ship.Fuel} → {ship.Fuel - data.constants.dockFuelCost}).
            </div>
          {/if}
          <div style="display:flex;justify-content:flex-end;gap:8px">
            <button class="kbtn" style="padding:6px 14px" onclick={() => (showDockConfirm = false)}>Cancel</button>
            <button class="kbtn gold" style="padding:6px 14px" onclick={confirmDock}>
              {lowFuel ? 'Confirm Emergency Tow' : `Confirm Dock (-${data.constants.dockFuelCost} Fuel)`}
            </button>
          </div>
        </div>
      </div>
    </div>
  {/if}
{/if}

<style>
  .navbar {
    background: linear-gradient(to bottom, #262626, #141414);
    border-bottom: 1px solid #3a3a3a;
  }
  .nav-inner {
    max-width: 1140px;
    margin: 0 auto;
    padding: 0 18px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 38px;
  }
  .nav-links { display: flex; gap: 2px; height: 100%; align-items: center; }
  .nav-right { display: flex; align-items: center; gap: 12px; font-size: 12px; }
  .nav-tab {
    background: transparent;
    border: none;
    color: #b8b8b8;
    font-family: var(--sans);
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.5px;
    padding: 0 14px;
    height: 100%;
    cursor: pointer;
    text-transform: uppercase;
    border-right: 1px solid #292929;
  }
  .nav-tab:hover { color: #fff; background: #222; }
  .nav-tab.active { color: var(--blue); background: #101010; border-bottom: 2px solid var(--blue); }
  .brand { font-weight: 800; font-size: 14px; color: var(--gold); letter-spacing: 1px; margin-right: 16px; }
  .subbar { background: #141414; border-bottom: 1px solid #2a2a2a; padding: 5px 0; font-size: 12px; color: var(--muted); }
  .subbar-inner { max-width: 1140px; margin: 0 auto; padding: 0 18px; display: flex; justify-content: space-between; align-items: center; }
  .shell {
    flex: 1;
    max-width: 1140px;
    width: 100%;
    margin: 12px auto;
    padding: 0 18px;
    display: grid;
    grid-template-columns: 210px 1fr;
    gap: 12px;
    align-items: start;
  }
  .sidebar { display: flex; flex-direction: column; gap: 10px; }
  .main-col { display: flex; flex-direction: column; gap: 10px; }
  .info-line { display: flex; justify-content: space-between; padding: 4px 0; font-size: 12px; border-bottom: 1px solid #262626; }
  .info-line:last-child { border-bottom: none; }
  .stat-bar { margin-bottom: 8px; }
  .stat-bar:last-child { margin-bottom: 0; }
  .stat-lbl { display: flex; justify-content: space-between; font-size: 11px; font-weight: 700; margin-bottom: 2px; }
  .track { height: 11px; background: #0c0c0c; border: 1px solid #3a3a3a; border-radius: 2px; overflow: hidden; }
  .fill { height: 100%; transition: width 0.2s ease; }
  .status-pill { padding: 2px 8px; border-radius: 2px; font-size: 11px; font-weight: 700; color: #fff; }
  .bg-green { background: #3f7822; }
  .bg-red { background: #9c2b27; }
  .bg-amber { background: #9c6a15; }
  .slot-sm { width: 24px; height: 24px; border-radius: 4px; border: 1px solid #3f3f3f; object-fit: cover; background: #141414; }
  .confirm-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.72);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 50;
  }
  .confirm-box {
    width: min(440px, 92vw);
    border-color: #555;
  }

  @media (max-width: 768px) {
    .nav-inner {
      height: auto;
      flex-wrap: wrap;
      padding: 6px 12px;
      gap: 6px;
    }
    .nav-links {
      flex-wrap: wrap;
      height: auto;
    }
    .nav-tab {
      padding: 6px 10px;
      height: auto;
      border-right: none;
    }
    .subbar-inner {
      flex-direction: column;
      align-items: flex-start;
      gap: 2px;
      padding: 0 12px;
    }
    .shell {
      grid-template-columns: 1fr;
      padding: 0 12px;
    }
    .main-col {
      order: -1;
    }
    .sidebar {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 10px;
    }
  }

  @media (max-width: 520px) {
    .sidebar {
      grid-template-columns: 1fr;
    }
  }
</style>
