<script>
  let { name, size = 15 } = $props();
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  xmlns="http://www.w3.org/2000/svg"
  style="flex-shrink:0;vertical-align:middle"
>
  {#if name === 'laser' || name === 'mine'}
    <!-- Gold-yellow shaded lightning bolt with dark outline -->
    <polygon
      points="13,2 4,14 11,14 10,22 20,10 13,10"
      fill="url(#g-gold)"
      stroke="#1a1200"
      stroke-width="1.6"
      stroke-linejoin="round"
    />
  {:else if name === 'credits'}
    <!-- Green-gold credit bill/chip -->
    <rect x="2" y="5" width="20" height="14" rx="2.5" fill="url(#g-green)" stroke="#11240a" stroke-width="1.5" />
    <rect x="4.5" y="7.5" width="15" height="9" rx="1.2" fill="none" stroke="#c8f59b" stroke-width="1" opacity="0.7" />
    <circle cx="12" cy="12" r="3" fill="#e5f9cb" stroke="#2c5916" stroke-width="1" />
  {:else if name === 'fuel'}
    <!-- Green-steel fuel cell -->
    <rect x="5" y="4" width="14" height="17" rx="2" fill="url(#g-green)" stroke="#0f2108" stroke-width="1.5" />
    <rect x="8" y="2" width="8" height="3" rx="1" fill="#9ca3af" stroke="#111" stroke-width="1.2" />
    <rect x="8" y="8" width="8" height="7" rx="1" fill="#d9f99d" stroke="#254c12" stroke-width="1" />
  {:else if name === 'heat'}
    <!-- Orange-red shaded flame -->
    <path
      d="M12 2C12 2 18 7.5 18 13.5C18 17.6 15.3 21 12 21C8.7 21 6 17.6 6 13.5C6 10.5 7.8 7.8 9.2 6.5C9.2 8.5 10.4 9.5 10.4 9.5C10.4 9.5 10.2 5.5 12 2Z"
      fill="url(#g-fire)"
      stroke="#2b0905"
      stroke-width="1.4"
      stroke-linejoin="round"
    />
    <path d="M12 12C13.6 14 14 16 12 18.5C10 16 10.4 14 12 12Z" fill="#fef08a" />
  {:else if name === 'hull'}
    <!-- Steel-blue armored shield -->
    <path
      d="M12 2L4 5.5V11.5C4 16.8 7.4 20.8 12 22C16.6 20.8 20 16.8 20 11.5V5.5L12 2Z"
      fill="url(#g-blue)"
      stroke="#0b1b2e"
      stroke-width="1.5"
      stroke-linejoin="round"
    />
    <path d="M12 4.5V19.5C15.2 18.4 17.5 15.4 17.5 11.5V6.8L12 4.5Z" fill="rgba(255,255,255,0.18)" />
  {:else if name === 'cargo'}
    <!-- Amber-steel crate -->
    <rect x="3" y="4" width="18" height="16" rx="2" fill="url(#g-gold)" stroke="#241802" stroke-width="1.5" />
    <line x1="3" y1="9" x2="21" y2="9" stroke="#241802" stroke-width="1.4" />
    <line x1="12" y1="9" x2="12" y2="20" stroke="#241802" stroke-width="1.2" />
    <rect x="9.5" y="5.5" width="5" height="2" rx="0.5" fill="#fef3c7" />
  {:else if name === 'scan'}
    <!-- Cyan radar -->
    <circle cx="12" cy="12" r="9.5" fill="url(#g-blue)" stroke="#0b1b2e" stroke-width="1.5" />
    <circle cx="12" cy="12" r="5.5" fill="none" stroke="#bae6fd" stroke-width="1.2" opacity="0.8" />
    <path d="M12 12L18 6" stroke="#fef08a" stroke-width="2" stroke-linecap="round" />
    <circle cx="12" cy="12" r="2" fill="#fff" />
  {:else if name === 'dock'}
    <!-- Orbital space station (ring + central hub + solar/docking arms) -->
    <circle cx="12" cy="12" r="7.5" fill="none" stroke="url(#g-steel)" stroke-width="2.4" />
    <line x1="2.5" y1="12" x2="21.5" y2="12" stroke="#94a3b8" stroke-width="1.8" stroke-linecap="round" />
    <line x1="12" y1="2.5" x2="12" y2="21.5" stroke="#94a3b8" stroke-width="1.8" stroke-linecap="round" />
    <circle cx="12" cy="12" r="3.4" fill="url(#g-gold)" stroke="#1f1603" stroke-width="1.3" />
    <circle cx="12" cy="12" r="1.2" fill="#fef3c7" />
  {:else if name === 'codex'}
    <!-- Amber-cream field manual -->
    <rect x="4" y="3" width="16" height="18" rx="2" fill="url(#g-gold)" stroke="#241802" stroke-width="1.5" />
    <rect x="7" y="6" width="10" height="3" rx="0.6" fill="#fef3c7" />
    <line x1="7" y1="12" x2="17" y2="12" stroke="#451a03" stroke-width="1.5" />
    <line x1="7" y1="15.5" x2="14" y2="15.5" stroke="#451a03" stroke-width="1.5" />
  {:else if name === 'extracted'}
    <!-- Silver-amber pickaxe -->
    <path d="M5 19L15 9" stroke="#d97706" stroke-width="2.6" stroke-linecap="round" />
    <path d="M9 5C13 4 17.5 6.5 19 11C16 9.5 13.5 9.5 11.5 11.5C12.5 8.5 11 6.5 9 5Z" fill="url(#g-steel)" stroke="#111827" stroke-width="1.3" stroke-linejoin="round" />
  {:else if name === 'cleared'}
    <!-- Gold star -->
    <polygon
      points="12,2 15,8.5 22,9.3 17,14 18.3,21 12,17.5 5.7,21 7,14 2,9.3 9,8.5"
      fill="url(#g-gold)"
      stroke="#241802"
      stroke-width="1.4"
      stroke-linejoin="round"
    />
  {:else if name === 'wrench'}
    <!-- Steel-blue wrench -->
    <path
      d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.7-3.7a5 5 0 0 1-6.9 6.9l-6.9 6.9a2 2 0 0 1-2.8-2.8l6.9-6.9a5 5 0 0 1 6.9-6.9l-3.9 3.5z"
      fill="url(#g-steel)"
      stroke="#0f172a"
      stroke-width="1.4"
      stroke-linejoin="round"
    />
  {:else if name === 'alert'}
    <!-- Red-amber warning triangle -->
    <polygon points="12,3 22,20 2,20" fill="url(#g-fire)" stroke="#2b0905" stroke-width="1.5" stroke-linejoin="round" />
    <rect x="11" y="9" width="2" height="5.5" rx="0.8" fill="#fff" />
    <circle cx="12" cy="17" r="1.2" fill="#fff" />
  {:else}
    <!-- Comms / Radio -->
    <circle cx="12" cy="12" r="9" fill="url(#g-blue)" stroke="#0b1b2e" stroke-width="1.4" />
    <circle cx="12" cy="12" r="3" fill="#fef08a" />
  {/if}

  <defs>
    <linearGradient id="g-gold" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="#fde047" />
      <stop offset="100%" stop-color="#d97706" />
    </linearGradient>
    <linearGradient id="g-green" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="#86efac" />
      <stop offset="100%" stop-color="#3f7822" />
    </linearGradient>
    <linearGradient id="g-fire" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="#fb923c" />
      <stop offset="100%" stop-color="#dc2626" />
    </linearGradient>
    <linearGradient id="g-blue" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="#7dd3fc" />
      <stop offset="100%" stop-color="#1d4ed8" />
    </linearGradient>
    <linearGradient id="g-steel" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="#f1f5f9" />
      <stop offset="100%" stop-color="#64748b" />
    </linearGradient>
  </defs>
</svg>
