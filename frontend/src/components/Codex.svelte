<script>
  import GameIcon from './GameIcon.svelte';
  let { data, onClose } = $props();
  const totalWeight = $derived(data.sizeTiers.reduce((acc, s) => acc + s.Weight, 0));
</script>

<div class="box">
  <div class="box-hdr">
    <span class="ilbl"><GameIcon name="codex" size={15} /> Field Guide &amp; Codex</span>
    <button class="kbtn" style="padding:3px 10px" onclick={onClose}>Close</button>
  </div>
  <div class="box-body codex-grid">
    <div>
      <div class="c-gold ilbl" style="margin-bottom:6px"><GameIcon name="scan" size={14} /> Asteroid Classes</div>
      <table>
        <thead><tr><th>Class</th><th>Base Mass</th><th class="num">Ti%</th></tr></thead>
        <tbody>
          {#each data.templates as c}
            <tr><td>{c.Class}</td><td>{c.MinMass}-{c.MaxMass}t</td><td class="num">{Math.round(c.TitaniumChance * 100)}%</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
    <div>
      <div class="c-gold ilbl" style="margin-bottom:6px"><GameIcon name="cleared" size={14} /> Body Size Tiers</div>
      <table>
        <thead><tr><th>Tier</th><th class="num">Odds</th><th class="num">Mult</th><th class="num">Ti+</th></tr></thead>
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
    <div style="grid-column:1/-1;border-top:1px solid var(--border);padding-top:10px;font-size:12px;line-height:1.7">
      • <strong>Scan:</strong> -{data.constants.scanFuelCost} fuel, cools -{data.constants.scanCoolAmount}% heat<br />
      • <strong>Mine:</strong> +{data.constants.mineHeatCost}% heat/pulse; 100% triggers OVERHEAT (-{data.constants.overheatHullDamage} hull)<br />
      • <strong>Dock:</strong> -{data.constants.dockFuelCost} fuel, cools drill, opens Station (&lt;{data.constants.dockFuelCost} fuel triggers {data.constants.emergencyTowFee} cr Emergency Tow)
    </div>
  </div>
</div>

<style>
  .codex-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }

  @media (max-width: 680px) {
    .codex-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
