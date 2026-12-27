---
name: Hades
description: Orpheus karaoke administration in Eurydice
colors:
  bg: "#101114"
  panel: "#191b20"
  line: "#303239"
  text: "#f6f6f8"
  muted: "#adb0bb"
  yellow: "#ffcf4a"
  lilac: "#ae9aff"
  green: "#72e2b4"
  red: "#ff9b9f"
typography:
  headline:
    fontSize: "2rem"
    fontWeight: 690
    lineHeight: 1.2
    letterSpacing: "-0.03em"
  title:
    fontSize: "1.175rem"
    fontWeight: 640
    lineHeight: 1.2
    letterSpacing: "-0.02em"
  metric:
    fontSize: "2.1rem"
    fontWeight: 650
    lineHeight: 1.2
    letterSpacing: "-0.03em"
  body:
    fontFamily: '-apple-system, BlinkMacSystemFont, "Segoe UI", system-ui, sans-serif'
    fontSize: "0.9375rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontSize: "0.875rem"
    fontWeight: 550
    lineHeight: 1.5
rounded:
  control: "9px"
  panel: "16px"
  badge: "2rem"
spacing:
  icon: "0.55rem"
  actions: "0.75rem"
  panels: "1.25rem"
  inset: "1.65rem"
components:
  button:
    backgroundColor: "#24262c"
    textColor: "{colors.text}"
    rounded: "{rounded.control}"
    padding: "0.55rem 0.92rem"
  button-primary:
    backgroundColor: "{colors.yellow}"
    textColor: "#241a07"
  button-danger:
    backgroundColor: "#391f24"
    textColor: "{colors.red}"
  button-quiet:
    textColor: "{colors.muted}"
    padding: "0.55rem"
  input:
    backgroundColor: "#111217"
    rounded: "{rounded.control}"
    padding: "0.7rem 0.88rem"
  navigation-current:
    textColor: "{colors.yellow}"
    typography: "{typography.label}"
  badge-live:
    backgroundColor: "#1d3931"
    textColor: "{colors.green}"
    rounded: "{rounded.badge}"
    padding: "0.22rem 0.65rem"
  activity:
    backgroundColor: "{colors.panel}"
    rounded: "{rounded.panel}"
    padding: "1.45rem 1.65rem 1.6rem"
---

# Design System: Hades

## Overview

**Creative North Star: "The mixing desk"**

The Hades waveform reappears in the rhythm of the daily bars. A shared baseline lets an administrator compare songs sung with sessions started on any given day.

Sign-in and setup give half the screen to a vinyl record in a yellow sleeve. Inside the console, that yellow narrows to marks, selections and actions.

**Key Characteristics:**
- Four totals share one panel.
- Paired bars carry the same order and colors as the legend.
- Thin rules separate rows on charcoal.

## Colors

Warm white carries the figures. Muted gray carries dates, units and secondary labels.

### Primary
Gold marks songs sung, the current section, keyboard focus and primary actions.

### Secondary
Lilac marks sessions in the chart. Green identifies live activity. Rose flags destructive actions and errors.

### Neutral
Use the darker charcoal for the page and the lighter charcoal for panels. Outline each panel with a fine gray line.

**The Series Order Rule.** Read songs first and sessions second in each pair of bars, the legend and the tooltip.

## Typography

Use the platform sans serif with tabular numerals. Totals slightly outsize the page heading. Compact section titles leave room for a range selector or link. Keep dates and supporting text quieter than the values they qualify.

## Layout

Center the console at 92% width up to 1248px. Give the chart 2.1 shares of the available width and averages one share, with a 330px minimum for averages.

At 1000px and below, stack the session detail panels. At 800px, move navigation to its own row, stack the overview panels, pair the totals in two columns and reflow wide tables into labeled rows. At 410px, keep the navigation text and hide its icons.

## Elevation & Depth

Panels sit flat. A soft shadow separates the tooltip from the bars beneath it. A dark backdrop isolates a confirmation dialog.

## Shapes

Panels and dialogs share rounded corners. Controls use a tighter curve. Status pills combine a round dot with a word. Bars have rounded tops and square bases.

## Components

- **Buttons.** Use gold for submission, charcoal for secondary actions, rose for destructive actions and quiet icons for dismissing or signing out. Hover lightens the surface. Disabled buttons fade to 55% opacity.
- **Fields.** Put the label above a dark inset field. Keep error text visible on a tinted background.
- **Navigation.** Underline the current link. Extend the session link and its focus outline across the row.
- **Activity.** Show the period and UTC beside the data. Hover, tap or focus a day to inspect both counts. Arrow keys move between days and Escape dismisses the tooltip.

## Do's and Don'ts

### Do:
- **Do** keep the 3px gold focus outline on controls.
- **Do** respect reduced motion by disabling color transitions.

### Don't:
- **Don't** separate the four totals into individual cards.
- **Don't** rely on a green dot alone to identify an active session.
