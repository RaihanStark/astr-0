<script>
  import GameIcon from './GameIcon.svelte';
  import asteroidImg from '../assets/icons/asteroid.jpg';
  let { data, act, openStation, dismissedAlert, onDismissAlert } = $props();

  const criticalAlert = $derived.by(() => {
    const ship = data.state.Ship;
    const t = data.state.Target;
    if (ship.Hull <= 0) return { key: 'hull', title: 'HULL CRITICAL!', msg: 'Hull integrity at 0. Dock at Orbital Station for emergency repair.' };
    if (ship.Overheated) return { key: 'heat', title: 'OVERHEAT!', msg: `Drill locked at ${ship.Heat}% heat. Wait for passive cooling or dock at station.` };
    if (ship.Fuel < data.constants.scanFuelCost) return { key: 'fuel', title: 'LOW FUEL!', msg: `Only ${ship.Fuel} fuel left (need ${data.constants.scanFuelCost} to scan). Dock at Orbital Station.` };
    if (data.cargoFree === 0) return { key: 'cargo', title: 'CARGO FULL!', msg: `Hold at ${data.cargoUsed}/${ship.CargoCapacity}t. Dock at Orbital Station to sell ore.` };
    if (t.RemainingMass === 0) return { key: 'depleted', title: 'ROCK DEPLETED!', msg: `${t.Name} has 0t remaining. Scan a new rock to continue mining.` };
    return null;
  });

  function rockArt(cls, depleted) {
    if (depleted) return "       .   *    .    \n    .    .   .    .  \n      [ NO MASS ]    \n    .   *     .  *   ";
    if (cls.startsWith('M-Type')) return "       _.-'''''-._   \n     .'  ##   ##  '. \n    /   ###   ###   \\\n    \\   '##' '##'   /\n     '._         _.' ";
    if (cls.startsWith('S-Type')) return "        .---.__      \n      .'  o  . '.    \n     /  .   o    \\   \n     \\   o    .  /   \n      '._  .___.'    ";
    return "       .---.         \n     .' : : '.       \n    /  :   :  \\      \n    \\   : :   /      \n     '._..._.'       ";
  }

  function logClass(line) {
    if (line.includes('Titanium')) return 'c-blue';
    if (line.includes('Sold') || line.includes('Upgraded') || line.includes('Expanded')) return 'c-green';
    if (
      line.includes('full') || line.includes('depleted') || line.includes('Need') ||
      line.includes('Out of fuel') || line.includes('Emergency') || line.includes('OVERHEAT') ||
      line.includes('overheated') || line.includes('critical')
    ) return 'c-red';
    return '';
  }
</script>

{#if criticalAlert && dismissedAlert !== criticalAlert.key}
  <div class="result-banner warn">
    <div>
      <div class="result-title ilbl"><GameIcon name="alert" size={18} /> {criticalAlert.title}</div>
      <div style="font-size:12px;margin-top:2px">{criticalAlert.msg}</div>
    </div>
    <button class="kbtn" style="padding:4px 10px" onclick={() => onDismissAlert(criticalAlert.key)}>Close</button>
  </div>
{/if}

<div class="action-deck">
  <button
    class="kbtn gold"
    disabled={data.state.Ship.Overheated || data.state.Ship.Hull <= 0 || data.state.Target.RemainingMass === 0 || data.cargoFree === 0}
    onclick={() => act('mine')}
  >
    <span class="ilbl" style="justify-content:center"><GameIcon name="laser" size={15} /> Mine Pulse</span>
    <small>+{data.constants.mineHeatCost}% Heat</small>
  </button>
  <button
    class="kbtn blue"
    disabled={data.state.Ship.Fuel < data.constants.scanFuelCost}
    onclick={() => act('scan')}
  >
    <span class="ilbl" style="justify-content:center"><GameIcon name="scan" size={15} /> Scan New Rock</span>
    <small>-{data.constants.scanFuelCost} Fuel</small>
  </button>
  <button class="kbtn" onclick={openStation}>
    <span class="ilbl" style="justify-content:center"><GameIcon name="dock" size={15} /> Dock at Station</span>
    <small>-{data.constants.dockFuelCost} Fuel</small>
  </button>
</div>

<div class="box">
  <div class="box-hdr">
    <span>{data.state.Target.Name} — {data.state.Target.SizeTier} ({data.state.Target.Class})</span>
    {#if data.state.Target.RemainingMass === 0}
      <span class="c-red">DEPLETED</span>
    {:else if data.state.Target.RemainingMass <= data.state.Target.MaxMass / 2}
      <span class="c-gold">FRACTURED</span>
    {:else}
      <span class="c-green">INTACT</span>
    {/if}
  </div>
  <div class="box-body" style="display:flex;flex-direction:column;gap:10px">
    <div class="hp-wrap">
      <div
        class="hp-fill"
        style="width:{data.state.Target.MaxMass > 0 ? (data.state.Target.RemainingMass / data.state.Target.MaxMass) * 100 : 0}%"
      ></div>
      <div class="hp-text">Mass: {data.state.Target.RemainingMass} / {data.state.Target.MaxMass}t</div>
    </div>
    <div class="target-split">
      <button type="button" class="rock-box" onclick={() => act('mine')} title="Click to mine">
        {#if data.state.Target.RemainingMass === 0}
          <span class="c-red" style="font-family:var(--mono);font-size:12px">[ DEPLETED ]</span>
        {:else}
          <img
            src={asteroidImg}
            alt={data.state.Target.Name}
            class="rock-img"
            style="filter:{data.state.Target.Class.startsWith('M-Type') ? 'hue-rotate(15deg) saturate(1.2)' : data.state.Target.Class.startsWith('S-Type') ? 'sepia(0.25)' : 'none'}"
          />
        {/if}
      </button>
      <table>
        <tbody>
          <tr><td class="c-muted">Designation</td><td class="num">{data.state.Target.Name}</td></tr>
          <tr><td class="c-muted">Size Tier</td><td class="num">{data.state.Target.SizeTier}</td></tr>
          <tr><td class="c-muted">Class</td><td class="num">{data.state.Target.Class}</td></tr>
          <tr>
            <td class="c-muted">Composition</td>
            <td class="num">
              {Math.round((1 - data.state.Target.TitaniumChance) * 100)}% Iron /
              <span class="c-blue">{Math.round(data.state.Target.TitaniumChance * 100)}% Ti</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</div>

<div class="box">
  <div class="box-hdr"><span class="ilbl"><GameIcon name="comms" size={14} /> Ship Comms &amp; Event Feed</span></div>
  <div class="log-wrap">
    {#each (data.state.Log || []).slice().reverse() as line}
      <div class="log-row {logClass(line)}">{line}</div>
    {/each}
  </div>
</div>

<style>
  .result-banner {
    background: linear-gradient(to bottom, #20241c, #151713);
    border: 1px solid #3c4a2b;
    border-radius: 3px;
    padding: 10px 14px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
  }
  .result-banner.warn {
    background: linear-gradient(to bottom, #291a1a, #191111);
    border-color: #6e2b2b;
  }
  .result-title { font-size: 16px; font-weight: 900; font-style: italic; color: #a6e22e; letter-spacing: 0.5px; }
  .result-banner.warn .result-title { color: var(--red); }

  .action-deck { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 8px; }
  .hp-wrap { background: #0d0d0d; border: 1px solid #3f3f3f; border-radius: 2px; height: 22px; position: relative; overflow: hidden; }
  .hp-fill { height: 100%; background: linear-gradient(to bottom, #6cb333, #42751b); transition: width 0.2s ease; }
  .hp-text { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; font-size: 11px; font-weight: 700; color: #fff; text-shadow: 0 1px 2px #000; }

  .target-split { display: grid; grid-template-columns: 200px 1fr; gap: 12px; align-items: stretch; }
  .rock-box { background: #101010; border: 1px solid #333; display: flex; align-items: center; justify-content: center; padding: 6px; cursor: pointer; overflow: hidden; }
  .rock-box:hover { border-color: var(--gold); }
  .rock-img { width: 132px; height: 132px; object-fit: cover; border-radius: 4px; }

  .log-wrap { max-height: 165px; overflow-y: auto; font-family: var(--mono); font-size: 12px; }
  .log-row { padding: 4px 10px; border-bottom: 1px solid #252525; word-break: break-word; }
  .log-row:nth-child(even) { background: var(--row-alt); }

  @media (max-width: 600px) {
    .action-deck {
      grid-template-columns: 1fr;
    }
    .target-split {
      grid-template-columns: 1fr;
    }
    .result-banner {
      flex-wrap: wrap;
    }
  }
</style>
