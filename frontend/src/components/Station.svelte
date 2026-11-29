<script>
  let { data, act, onUndock } = $props();
</script>

<div class="box">
  <div class="box-hdr">
    <span>Orbital Station // Loadout &amp; Services</span>
    <button class="kbtn" style="padding:3px 10px" onclick={onUndock}>Undock</button>
  </div>
  <div class="box-body" style="display:grid;grid-template-columns:230px 1fr;gap:12px">
    <div class="box" style="background:#141414">
      <div class="box-hdr"><span>Current Rig Loadout</span></div>
      <table>
        <tbody>
          <tr><td class="c-muted">Laser Drill</td><td class="num">Lv.{data.state.Ship.DrillLevel}</td></tr>
          <tr><td class="c-muted">Cargo Bay</td><td class="num">{data.state.Ship.CargoCapacity}t</td></tr>
          <tr><td class="c-muted">Heatsink</td><td class="num">Lv.{data.state.Ship.HeatsinkLevel}</td></tr>
          <tr><td class="c-muted">Fuel Tank</td><td class="num">{data.state.Ship.MaxFuel}</td></tr>
        </tbody>
      </table>
    </div>
    <div>
      <div class="c-gold" style="font-size:12px;margin-bottom:8px">
        {data.message || 'Drill cooled to 0%.'}
      </div>
      <table>
        <thead>
          <tr><th>Service / Upgrade</th><th>Tier</th><th>Effect</th><th class="num">Cost / Payout</th><th class="num">Action</th></tr>
        </thead>
        <tbody>
          {#each data.stationOptions as opt}
            <tr>
              <td><strong>{opt.name}</strong></td>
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
</div>
