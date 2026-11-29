<script>
  import GameIcon from './GameIcon.svelte';
  import drillIcon from '../assets/icons/laser_drill.jpg';
  import cargoIcon from '../assets/icons/cargo_bay.jpg';
  import heatsinkIcon from '../assets/icons/heatsink.jpg';
  import fuelIcon from '../assets/icons/fuel_tank.jpg';
  let { data, act, onUndock } = $props();

  const services = $derived(
    data.stationOptions.filter((o) => o.action === 'sell' || o.action === 'service')
  );
  const upgrades = $derived(
    data.stationOptions.filter((o) => o.action !== 'sell' && o.action !== 'service')
  );
</script>

<div class="box">
  <div class="box-hdr" style="flex-wrap:wrap;gap:8px">
    <span class="ilbl"><GameIcon name="dock" size={15} /> Orbital Station</span>
    <div style="display:flex;align-items:center;gap:12px;flex-wrap:wrap">
      <span class="c-gold" style="font-size:12px;font-weight:400">{data.message || 'Drill cooled to 0%.'}</span>
      <button class="kbtn" style="padding:3px 10px" onclick={onUndock}>Undock</button>
    </div>
  </div>

  <div class="box-body station-grid">
    <!-- Left: Current Rig Loadout -->
    <div class="box" style="background:#141414">
      <div class="box-hdr"><span>Current Rig Loadout</span></div>
      <table>
        <tbody>
          <tr><td class="c-muted"><span class="ilbl"><img class="slot-sm" src={drillIcon} alt="Drill" /> Laser Drill</span></td><td class="num">Lv.{data.state.Ship.DrillLevel}</td></tr>
          <tr><td class="c-muted"><span class="ilbl"><img class="slot-sm" src={cargoIcon} alt="Cargo" /> Cargo Bay</span></td><td class="num">{data.state.Ship.CargoCapacity}t</td></tr>
          <tr><td class="c-muted"><span class="ilbl"><img class="slot-sm" src={heatsinkIcon} alt="Heatsink" /> Heatsink</span></td><td class="num">Lv.{data.state.Ship.HeatsinkLevel}</td></tr>
          <tr><td class="c-muted"><span class="ilbl"><img class="slot-sm" src={fuelIcon} alt="Fuel Tank" /> Fuel Tank</span></td><td class="num">{data.state.Ship.MaxFuel}</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Right: Separate Services & Upgrades Tables -->
    <div style="display:flex;flex-direction:column;gap:12px">
      <div class="box" style="background:#141414">
        <div class="box-hdr"><span>Station Services (Cargo &amp; Maintenance)</span></div>
        <div class="table-scroll">
        <table>
          <thead>
            <tr><th>Service</th><th>Status</th><th>Effect</th><th class="num">Cost / Payout</th><th class="num">Action</th></tr>
          </thead>
          <tbody>
            {#each services as opt}
              <tr>
                <td>
                  <span class="ilbl">
                    {#if opt.action === 'sell'}<span class="slot-md"><GameIcon name="credits" size={20} /></span>
                    {:else}<span class="slot-md"><GameIcon name="wrench" size={20} /></span>
                    {/if}
                    <strong>{opt.name}</strong>
                  </span>
                </td>
                <td>{opt.detail}</td>
                <td class="c-muted">{opt.effect}</td>
                <td class="num {opt.ready ? 'c-green' : 'c-muted'}">{opt.costLabel}</td>
                <td class="num">
                  <button
                    class="kbtn {opt.ready ? 'gold' : ''}"
                    style="padding:4px 10px"
                    disabled={!opt.ready}
                    onclick={() => act(opt.action)}
                  >
                    Confirm
                  </button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
        </div>
      </div>

      <div class="box" style="background:#141414">
        <div class="box-hdr"><span>Rig Upgrades</span></div>
        <div class="table-scroll">
        <table>
          <thead>
            <tr><th>Module</th><th>Tier</th><th>Effect</th><th class="num">Cost</th><th class="num">Action</th></tr>
          </thead>
          <tbody>
            {#each upgrades as opt}
              <tr>
                <td>
                  <span class="ilbl">
                    {#if opt.action === 'upgrade_drill'}<img class="slot-md" src={drillIcon} alt="Laser Drill" />
                    {:else if opt.action === 'upgrade_cargo'}<img class="slot-md" src={cargoIcon} alt="Cargo Bay" />
                    {:else if opt.action === 'upgrade_heatsink'}<img class="slot-md" src={heatsinkIcon} alt="Heatsink" />
                    {:else}<img class="slot-md" src={fuelIcon} alt="Fuel Tank" />
                    {/if}
                    <strong>{opt.name}</strong>
                  </span>
                </td>
                <td>{opt.detail}</td>
                <td class="c-muted">{opt.effect}</td>
                <td class="num {opt.ready ? 'c-green' : 'c-muted'}">{opt.costLabel}</td>
                <td class="num">
                  <button
                    class="kbtn {opt.ready ? 'gold' : ''}"
                    style="padding:4px 10px"
                    disabled={!opt.ready}
                    onclick={() => act(opt.action)}
                  >
                    Upgrade
                  </button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
        </div>
      </div>
    </div>
  </div>
</div>

<style>
  .station-grid {
    display: grid;
    grid-template-columns: 230px 1fr;
    gap: 12px;
    align-items: start;
  }
  .table-scroll {
    overflow-x: auto;
  }
  .slot-sm { width: 22px; height: 22px; border-radius: 4px; border: 1px solid #3f3f3f; object-fit: cover; background: #141414; }
  .slot-md { width: 34px; height: 34px; border-radius: 5px; border: 1px solid #444; object-fit: cover; background: #141414; display: inline-flex; align-items: center; justify-content: center; flex-shrink: 0; }

  @media (max-width: 768px) {
    .station-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
