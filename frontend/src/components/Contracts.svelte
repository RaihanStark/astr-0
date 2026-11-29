<script>
  import GameIcon from './GameIcon.svelte';
  let { data, act, onBack } = $props();

  const active = $derived(data.state.ActiveContract);
  const activeReady = $derived(active && active.Progress >= active.Target);
  const board = $derived(data.state.ContractBoard || []);

  function kindIcon(kind) {
    if (kind === 'mine_iron') return 'extracted';
    if (kind === 'mine_titanium') return 'scan';
    return 'cleared';
  }
</script>

<div class="box">
  <div class="box-hdr">
    <span class="ilbl"><GameIcon name="cleared" size={15} /> Corporate Contracts</span>
    <div style="display:flex;gap:8px">
      <button class="kbtn" style="padding:3px 10px" onclick={() => act('refresh_contracts')}>Refresh Board</button>
      <button class="kbtn" style="padding:3px 10px" onclick={onBack}>Back to Bridge</button>
    </div>
  </div>

  <div class="box-body" style="display:flex;flex-direction:column;gap:12px">
    <!-- Active Contract -->
    <div class="box" style="background:#141414">
      <div class="box-hdr">
        <span>Active Contract</span>
        {#if active}
          <span class="c-green">Reward: +{active.RewardCredits} cr</span>
        {/if}
      </div>
      <div class="box-body">
        {#if active}
          <div style="margin-bottom:8px;font-weight:700">{active.Title}</div>
          <div class="contract-row">
            <div class="hp-wrap" style="flex:1">
              <div
                class="hp-fill"
                style="background:linear-gradient(to bottom, #3a85b8, #23587d);width:{Math.min(100, (active.Progress / active.Target) * 100)}%"
              ></div>
              <div class="hp-text">Progress: {Math.min(active.Progress, active.Target)} / {active.Target}</div>
            </div>
            {#if activeReady}
              <button class="kbtn gold" style="padding:5px 14px" onclick={() => act('claim_contract')}>Claim Reward</button>
            {:else}
              <button class="kbtn" style="padding:5px 14px" onclick={() => act('abandon_contract')}>Abandon</button>
            {/if}
          </div>
        {:else}
          <div class="c-muted" style="font-size:12px">No active contract. Accept a mission from the board below.</div>
        {/if}
      </div>
    </div>

    <!-- Available Contracts Board -->
    <div class="box" style="background:#141414">
      <div class="box-hdr"><span>Available Contracts Board</span></div>
      <div class="table-scroll">
        <table>
          <thead>
            <tr><th>Mission</th><th class="num">Target</th><th class="num">Reward</th><th class="num">Action</th></tr>
          </thead>
          <tbody>
            {#if board.length === 0}
              <tr><td colspan="4" class="c-muted">No contracts on board. Click Refresh Board.</td></tr>
            {:else}
              {#each board as c, idx}
                <tr>
                  <td>
                    <span class="ilbl">
                      <GameIcon name={kindIcon(c.Kind)} size={15} />
                      <strong>{c.Title}</strong>
                    </span>
                  </td>
                  <td class="num">{c.Target}</td>
                  <td class="num c-green">+{c.RewardCredits} cr</td>
                  <td class="num">
                    <button
                      class="kbtn {active ? '' : 'gold'}"
                      style="padding:4px 12px"
                      disabled={!!active}
                      onclick={() => act('accept_contract', { index: idx })}
                    >
                      {active ? 'Slot Full' : 'Accept'}
                    </button>
                  </td>
                </tr>
              {/each}
            {/if}
          </tbody>
        </table>
      </div>
    </div>
  </div>
</div>

<style>
  .hp-wrap { background: #0d0d0d; border: 1px solid #3f3f3f; border-radius: 2px; height: 22px; position: relative; overflow: hidden; }
  .hp-fill { height: 100%; transition: width 0.2s ease; }
  .hp-text { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; font-size: 11px; font-weight: 700; color: #fff; text-shadow: 0 1px 2px #000; }
  .contract-row { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
  .table-scroll { overflow-x: auto; }
</style>
