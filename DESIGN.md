---
name: bicicheck
description: Street-fast verdicts on shared bikes, in warm cream and committed red.
colors:
  brand-red: "#e0231a"
  brand-red-deep: "#a8160f"
  ink: "#1d1814"
  cream: "#faf3e8"
  paper: "#fffcf6"
  muted: "#6b5f54"
  line: "#e4d8c6"
  go-green: "#178248"
  okay-amber: "#f2b01e"
  broken-red: "#c4281c"
typography:
  display:
    fontFamily: "Bricolage Grotesque Variable, system-ui, sans-serif"
    fontSize: "clamp(2.25rem, 10vw, 3rem)"
    fontWeight: 800
    lineHeight: 1
    letterSpacing: "-0.02em"
  headline:
    fontFamily: "Bricolage Grotesque Variable, system-ui, sans-serif"
    fontSize: "1.375rem"
    fontWeight: 700
    lineHeight: 1.15
  title:
    fontFamily: "Inter Variable, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 700
    lineHeight: 1.3
  body:
    fontFamily: "Inter Variable, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.45
  label:
    fontFamily: "Inter Variable, system-ui, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 500
    lineHeight: 1.3
rounded:
  sm: "10px"
  md: "16px"
  lg: "24px"
  pill: "999px"
spacing:
  xs: "6px"
  sm: "12px"
  md: "20px"
  lg: "32px"
components:
  button-primary:
    backgroundColor: "{colors.brand-red}"
    textColor: "{colors.paper}"
    rounded: "{rounded.md}"
    padding: "18px 20px"
    height: "64px"
  button-dark:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.cream}"
    rounded: "{rounded.md}"
    height: "56px"
  chip:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "10px 16px"
  chip-selected:
    backgroundColor: "{colors.brand-red}"
    textColor: "{colors.paper}"
  input:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    height: "56px"
  verdict-card:
    backgroundColor: "{colors.go-green}"
    textColor: "{colors.paper}"
    rounded: "{rounded.lg}"
    padding: "24px"
---

# Design System: bicicheck

## 1. Overview

**Creative North Star: "The Street Verdict"**

A rider at the dock needs a straight answer, not a dashboard. The system is built like a hand-painted shopfront sign: one big confident word, warm paper behind it, and a single loud color doing the talking. Cream replaces white so the screen feels printed and sunlit rather than clinical; heavy grotesque type delivers the verdict; Barcelona red marks the one thing to tap.

Color strategy is **Committed**: red carries identity and every primary action, a saturated green (or amber, or red) floods the verdict card, and everything else stays warm neutral. Personality lives in the copy voice ("Vamos! Ride it.") and the chunky shapes, never in decoration. Light theme only: the scene is outdoors, daytime, glare on the screen.

This system rejects the official Bicing / city-transit app (dense, bureaucratic), generic SaaS / AI-slop (gradient cards, icon grids, hero metrics, glassmorphism) and Yelp-style review UI (stars, long text, accounts).

**Key Characteristics:**
- One verdict per screen, biggest thing on the page.
- Chunky, tactile controls with a hard colored bottom edge, not soft shadows.
- Warm cream ground, tinted neutrals only, no pure white or black.
- Rounded generously (16-24px), pills for chips and language switch.
- Status always pairs color with a face and a word.

## 2. Colors

Warm paper neutrals under one committed red, with traffic-light status colors reserved for verdicts.

### Primary
- **Barcelona Red** (#e0231a): Logo, primary button, selected chip, emphasis word in headings ("good?"). Carries the brand on roughly a third of the first screen.
- **Pressed Red** (#a8160f): The hard bottom edge of primary buttons and their pressed state.

### Secondary
- **Go Green** (#178248): Verdict card when the bike is good, and the dots next to healthy parts. White text on it passes AA at all sizes.
- **Okay Amber** (#f2b01e): Verdict card for mixed reports. Always uses Ink text, never white.
- **Broken Red** (#c4281c): Verdict card for bad bikes. Distinguished from brand red by the face icon and the word, never by hue alone.

### Neutral
- **Ink** (#1d1814): Body text, headings, the dark secondary button. A brown-black, never #000.
- **Cream** (#faf3e8): Page ground.
- **Paper** (#fffcf6): Inputs, chips, raised surfaces. The lightest value in the system.
- **Muted Brown** (#6b5f54): Secondary text, hints, timestamps. 5.4:1 on cream.
- **Line** (#e4d8c6): Hairline dividers and input borders.

### Named Rules
**The One Loud Thing Rule.** Per screen, exactly one element is fully saturated and large: the red scan button, the verdict card, or the send button. Everything else yields.
**The Face Plus Word Rule.** A status color never appears without a face icon and a word beside it.

## 3. Typography

**Display Font:** Bricolage Grotesque Variable (fallback system-ui, sans-serif)
**Body Font:** Inter Variable (fallback system-ui, sans-serif)

**Character:** A chunky, slightly quirky grotesque for shouting verdicts, paired with a neutral workhorse for everything readable.

### Hierarchy
- **Display** (800, clamp(2.25rem, 10vw, 3rem), 1.0, -0.02em): Screen headline and the verdict ("Vamos! Ride it.").
- **Headline** (700, 1.375rem, 1.15): Section titles ("Part by part", "What riders said").
- **Title** (700, 1rem, 1.3): Field labels, button text.
- **Body** (400, 1rem, 1.45): Copy and rider quotes. Max 65ch (never an issue at 32rem width).
- **Label** (500, 0.8125rem): Hints, timestamps, "Based on 14 rides in the last 7 days".

### Named Rules
**The Shout Once Rule.** Only one Display-size line per screen. If two things shout, nothing does.

## 4. Elevation

Flat. Depth is conveyed by tone (Paper on Cream) and by a hard 4px bottom edge on pressable controls, like a physical key. There are no blurred drop shadows.

### Shadow Vocabulary
- **Key edge** (`box-shadow: 0 4px 0 var(--red-deep)`): Primary buttons. Collapses to `0 1px 0` and translates 3px on `:active`.
- **Dark key edge** (`box-shadow: 0 4px 0 oklch(0.1 0.01 60)`): Dark secondary button.

### Named Rules
**The Physical Key Rule.** Pressable means a hard edge underneath. If it has a soft blurry shadow, it is wrong.

## 5. Components

### Buttons
- **Shape:** Chunky rounded rectangles (16px radius), 56-64px tall.
- **Primary:** Barcelona Red fill, Paper text, Pressed Red key edge. One per screen. The scan button also carries a icon tile and a two-line label (title + hint).
- **Dark:** Ink fill, Cream text, for the secondary-but-important action ("Report after riding").
- **Icon button:** Square, Paper fill, Line border (refresh, submit-arrow).
- **Hover / Focus:** Focus ring is 3px Ink with 2px offset. Pressed state travels down onto its edge.

### Chips
- **Style:** Paper fill, Line border, pill radius, 44px min height.
- **State:** Selected = Barcelona Red fill, Paper text, leading check mark (never color alone).

### Cards / Containers
- **Verdict card:** 24px radius, fills with the status color, Display-size verdict, small context line, large face icon top right. The only card; everything else sits straight on Cream.
- **Internal padding:** 24px.

### Inputs / Fields
- **Style:** Paper fill, 1px Line border, 16px radius, 56px tall. Optional fields use a dashed border.
- **Focus:** Border turns Ink, plus the 3px focus ring.
- **Error:** Broken Red text under the field with `role="alert"`.

### Navigation
- **Style:** Top bar on Cream, no fill. Left: logo mark and wordmark, or a back chevron with label. Right: "My reports" text link and a pill language switch (EN / ES / CA).

### Rider quotes
Quote text in Body, a Label timestamp below, a small status dot (with an accessible label) at the start. Separated by Line dividers, not boxes.

## 6. Do's and Don'ts

### Do:
- **Do** lead every screen with one Display-size line and one Barcelona Red or status-color element.
- **Do** pair every status color with a face icon and a word ("Great", "Okay", "Broken").
- **Do** keep copy short and a little cheeky; write like a local friend ("Vamos! Ride it.").
- **Do** use Cream (#faf3e8) as the ground and tint every neutral toward warm brown.
- **Do** keep tap targets at 44px or more, 56-64px for primary actions.

### Don't:
- **Don't** make it look like the official Bicing / city-transit app: no dense forms, no municipal red-and-white banner header.
- **Don't** drift into generic SaaS / AI-slop: no gradient cards, identical icon-card grids, hero metrics, glassmorphism or dark neon.
- **Don't** build Yelp-style review UI: no star ratings, no long-form reviews, no user profiles or accounts.
- **Don't** use `border-left` greater than 1px as a colored stripe on cards or alerts.
- **Don't** use `#000`, `#fff`, soft blurry shadows, gradient text or em dashes in copy.
- **Don't** rely on color alone to say good, okay or broken.
