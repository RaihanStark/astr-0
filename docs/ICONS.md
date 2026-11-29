# ASTR-0 — Icon Style Guide & Prompts

Keep all 2D painted game icons visually consistent across updates by reusing this shared prompt template and resize pipeline.

---

## Base Style Formula

> `2D painted sci-fi RPG game item icon of <SUBJECT>, centered on a solid dark charcoal (#141414) background, crisp rim lighting, high detail, no text, square 1:1.`

* For **target scanner bodies** (asteroids, moons, planets), use `#101010` deep dark background and `2D painted sci-fi RPG illustration of <SUBJECT>`.
* Keep all icons **text-free** and **centered** so they sit cleanly inside `slot-sm` (`22–24px`), `slot-md` (`34px`), and `rock-box` (`132px`) frames.

---

## Asset Sizing & Optimization

Save generated icons into `frontend/src/assets/icons/` and downscale them so the embedded Go binary stays lightweight:
* **Item / Ore / Module icons:** `128×128` JPEG (`quality=88, optimize=True`)
* **Scanner body illustrations:** `256×256` JPEG (`quality=88, optimize=True`)

```bash
python3 -c "
from PIL import Image
im = Image.open('input.jpg').resize((128, 128), Image.Resampling.LANCZOS)
im.save('frontend/src/assets/icons/<name>.jpg', 'JPEG', quality=88, optimize=True)
"
```

---

## Prompts Used (V0.3.0)

| File | Size | Prompt |
| :--- | :--- | :--- |
| `iron_ore.jpg` | `128×128` | `2D painted sci-fi RPG game item icon of a chunky raw iron ore rock with metallic veins, centered on a solid dark charcoal (#141414) background, crisp rim lighting, high detail, no text, square 1:1.` |
| `titanium_ore.jpg` | `128×128` | `2D painted sci-fi RPG game item icon of a gleaming silver-blue titanium ore crystal cluster, centered on a solid dark charcoal (#141414) background, crisp cyan rim lighting, high detail, no text, square 1:1.` |
| `laser_drill.jpg` | `128×128` | `2D painted sci-fi RPG game item icon of a heavy industrial mining laser drill head with amber-gold accents, centered on a solid dark charcoal (#141414) background, crisp rim lighting, high detail, no text, square 1:1.` |
| `cargo_bay.jpg` | `128×128` | `2D painted sci-fi RPG game item icon of an armored sci-fi cargo crate container with hazard stripes, centered on a solid dark charcoal (#141414) background, crisp rim lighting, high detail, no text, square 1:1.` |
| `heatsink.jpg` | `128×128` | `2D painted sci-fi RPG game item icon of a copper-and-steel spaceship thermal heatsink radiator module with glowing blue coolant pipes, centered on a solid dark charcoal (#141414) background, high detail, no text, square 1:1.` |
| `fuel_tank.jpg` | `128×128` | `2D painted sci-fi RPG game item icon of a pressurized green-and-steel spaceship fuel cell canister, centered on a solid dark charcoal (#141414) background, crisp rim lighting, high detail, no text, square 1:1.` |
| `asteroid.jpg` | `256×256` | `2D painted sci-fi RPG game illustration of a cratered space asteroid with faint metallic ore veins floating in deep dark space (#101010 background), crisp dramatic lighting, no text, square 1:1.` |
