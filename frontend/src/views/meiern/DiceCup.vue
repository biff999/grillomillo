<!-- Leather dice cup, upside down on the table. Illustration colors are fixed, not theme colors. -->
<template>
  <svg viewBox="0 0 200 220" class="w-full h-full overflow-visible" aria-label="Würfelbecher">
    <defs>
      <!-- Horizontal shading gives the cup its round look. -->
      <linearGradient id="dice-cup-leather" x1="0" x2="1" y1="0" y2="0">
        <stop offset="0" stop-color="#3a2010" />
        <stop offset="0.25" stop-color="#6b3f1f" />
        <stop offset="0.45" stop-color="#8f5d2e" />
        <stop offset="0.7" stop-color="#6b3f1f" />
        <stop offset="1" stop-color="#341c0d" />
      </linearGradient>
      <linearGradient id="dice-cup-band" x1="0" x2="1" y1="0" y2="0">
        <stop offset="0" stop-color="#2a170a" />
        <stop offset="0.45" stop-color="#5a341a" />
        <stop offset="1" stop-color="#25140a" />
      </linearGradient>
    </defs>

    <!-- Shadow on the table -->
    <ellipse cx="100" cy="212" rx="94" ry="8" fill="black" opacity="0.25" />

    <!-- Body -->
    <path d="M40 20 L12 200 Q100 218 188 200 L160 20 Z" fill="url(#dice-cup-leather)" />

    <!-- Side seam -->
    <path d="M142 32 L163 186" stroke="#2a170a" stroke-width="2" opacity="0.6" />
    <path d="M146 32 L167 186" stroke="#d9b38c" stroke-width="1.5" stroke-dasharray="5 4" opacity="0.7" />

    <!-- Highlight -->
    <path d="M66 32 L50 180" stroke="white" stroke-width="7" stroke-linecap="round" opacity="0.1" />

    <!-- Embossed die face (five) -->
    <g opacity="0.45">
      <rect x="80" y="88" width="40" height="40" rx="8" fill="none" stroke="#2a170a" stroke-width="2.5" />
      <circle cx="90" cy="98" r="3.5" fill="#2a170a" />
      <circle cx="110" cy="98" r="3.5" fill="#2a170a" />
      <circle cx="100" cy="108" r="3.5" fill="#2a170a" />
      <circle cx="90" cy="118" r="3.5" fill="#2a170a" />
      <circle cx="110" cy="118" r="3.5" fill="#2a170a" />
    </g>

    <!-- Rim band with stitching -->
    <path d="M16 176 Q100 194 184 176 L188 200 Q100 218 12 200 Z" fill="url(#dice-cup-band)" />
    <path d="M18 172 Q100 190 182 172" fill="none" stroke="#d9b38c" stroke-width="1.5" stroke-dasharray="6 5" />
    <path d="M14 194 Q100 211 186 194" fill="none" stroke="#d9b38c" stroke-width="1.5" stroke-dasharray="6 5" opacity="0.6" />

    <!-- Top stitching -->
    <path d="M37 38 Q100 50 163 38" fill="none" stroke="#d9b38c" stroke-width="1.5" stroke-dasharray="6 5" />

    <!-- Closed top -->
    <ellipse cx="100" cy="20" rx="60" ry="10" fill="#4a2a14" stroke="#2a170a" stroke-width="2" />
    <ellipse cx="100" cy="20" rx="48" ry="7" fill="none" stroke="#d9b38c" stroke-width="1.2" stroke-dasharray="5 4" opacity="0.8" />
  </svg>
</template>
