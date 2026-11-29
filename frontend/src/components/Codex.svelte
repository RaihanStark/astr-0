<script>
  import GameIcon from './GameIcon.svelte';
  import ironIcon from '../assets/icons/iron_ore.jpg';
  import titaniumIcon from '../assets/icons/titanium_ore.jpg';
  let { data, onClose } = $props();
  const totalWeight = $derived(data.sizeTiers.reduce((acc, s) => acc + s.Weight, 0));
</script>

<div class="box">
  <div class="box-hdr">
    <span class="ilbl"><GameIcon name="codex" size={15} /> Field Guide &amp; Codex</span>
    <button class="kbtn" style="padding:3px 10px" onclick={onClose}>Close</button>
  </div>
  <div class="box-body codex-grid">
    <div class="box" style="background:#141414">
      <div class="box-hdr"><span class="ilbl"><GameIcon name="scan" size={14} /> Asteroid Classes</span></div>
      <div class="table-scroll">
        <table>
          <thead><tr><th>Class</th><th>Base Mass</th><th class="num">Base Ti%</th></tr></thead>
          <tbody>
            {#each data.templates as c}
              <tr><td>{c.Class}</td><td>{c.MinMass}-{c.MaxMass}t</td><td class="num">{Math.round(c.TitaniumChance * 100)}%</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>

    <div class="box" style="background:#141414">
      <div class="box-hdr"><span class="ilbl"><GameIcon name="cleared" size={14} /> Body Size Tiers</span></div>
      <div class="table-scroll">
        <table>
          <thead><tr><th>Tier</th><th class="num">Odds</th><th class="num">Mass Mult</th><th class="num">Ti Bonus</th></tr></thead>
          <tbody>
            {#each data.sizeTiers as sz}
              <tr>
                <td>{sz.Name}</td>
                <td class="num">{Math.round((sz.Weight / totalWeight) * 100)}%</td>
                <td class="num">{sz.MassMult.toFixed(1)}x</td>
                <td class="num">+{Math.round(sz.TitaniumBonus * 100)}%</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>

    <div class="box" style="background:#141414">
      <div class="box-hdr"><span class="ilbl"><GameIcon name="credits" size={14} /> Ore Valuation</span></div>
      <div class="table-scroll">
        <table>
          <thead><tr><th>Ore</th><th class="num">Price</th><th>Notes</th></tr></thead>
          <tbody>
            <tr>
              <td><span class="ilbl"><img class="slot-sm" src={ironIcon} alt="Iron" /> Iron</span></td>
              <td class="num">{data.ores.Iron.BaseValue} cr/t</td>
              <td class="c-muted">Common structural ore</td>
            </tr>
            <tr>
              <td class="c-blue"><span class="ilbl"><img class="slot-sm" src={titaniumIcon} alt="Titanium" /> Titanium</span></td>
              <td class="num">{data.ores.Titanium.BaseValue} cr/t</td>
              <td class="c-muted">High-value alloy ore</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <div class="box" style="background:#141414">
      <div class="box-hdr"><span class="ilbl"><GameIcon name="wrench" size={14} /> Upgrade Formulas</span></div>
      <div class="table-scroll">
        <table>
          <thead><tr><th>Module</th><th>Cost Formula</th><th>Effect / Tier</th></tr></thead>
          <tbody>
            <tr><td>Laser Drill</td><td>50 &times; 1.65^(lv-1) cr</td><td class="c-muted">+1t mined per pulse</td></tr>
            <tr><td>Cargo Bay</td><td>90 &times; 1.75^tier cr</td><td class="c-muted">+5t hold capacity</td></tr>
            <tr><td>Heatsink</td><td>75 &times; 1.65^(lv-1) cr</td><td class="c-muted">+3% cooling / 500ms</td></tr>
            <tr><td>Fuel Tank</td><td>80 &times; 1.65^tier cr</td><td class="c-muted">+25 max fuel &amp; top-off</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <div class="box" style="grid-column:1/-1;background:#141414">
      <div class="box-hdr"><span>Rig Systems &amp; Rules</span></div>
      <div class="table-scroll">
        <table>
          <thead><tr><th>Action / State</th><th>Resource Cost</th><th>Effect / Rule</th></tr></thead>
          <tbody>
            <tr><td><strong>Standard Laser</strong></td><td>-{data.constants.standardFuelPerSec} Fuel/s, +{data.constants.mineHeatCost}% Heat/s</td><td class="c-muted">Extracts Drill Level tons/s (heat reduced by Heatsink)</td></tr>
            <tr><td><strong>Overcharge Beam</strong></td><td>-{data.constants.overchargeFuelPerSec} Fuel/s, +{data.constants.overchargeHeatCost}% Heat/s</td><td class="c-muted">2x yield &amp; +15% Ti chance, higher Gas Pocket hazard</td></tr>
            <tr><td><strong>Passive Cooling</strong></td><td>-{data.constants.passiveCoolPerTick}%+ / 500ms</td><td class="c-muted">Cools automatically when laser is off (+3% per Heatsink Lv)</td></tr>
            <tr><td><strong>Live Events</strong></td><td>Rich Vein / Hazard</td><td class="c-muted">Rich Vein = 100% Ti for 3s; Gas Pocket / Meteor = -5 to -8 Hull</td></tr>
            <tr><td><strong>Overheat (100%)</strong></td><td>-{data.constants.overheatHullDamage} Hull</td><td class="c-muted">Locks drill until Heat reaches 0%; hull repairs at 2 cr/unit</td></tr>
            <tr><td><strong>Scan New Rock</strong></td><td>-{data.constants.scanFuelCost} Fuel</td><td class="c-muted">Locates a new asteroid and cools -{data.constants.scanCoolAmount}% Heat</td></tr>
            <tr><td><strong>Dock at Station</strong></td><td>-{data.constants.dockFuelCost} Fuel</td><td class="c-muted">Cools drill to 0%; &lt;{data.constants.dockFuelCost} fuel triggers Emergency Tow (max {data.constants.emergencyTowFee} cr, +15 fuel, -30% cargo)</td></tr>
            <tr><td><strong>Orbital Bank</strong></td><td>+20% Origination</td><td class="c-muted">Manual repay; +10% interest per dock; after 5 docks Bank seizes Credits &amp; 1 Upgrade tier</td></tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</div>

<style>
  .codex-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }
  .table-scroll { overflow-x: auto; }
  .slot-sm { width: 20px; height: 20px; border-radius: 3px; border: 1px solid #3f3f3f; object-fit: cover; background: #141414; }

  @media (max-width: 720px) {
    .codex-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
