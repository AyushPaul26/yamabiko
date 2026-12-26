# How Yamabiko looks and sounds

A community project gets its shape from many hands. This page keeps them pointed the same way.

## The logo

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
  <img alt="A mountain with two ears and an open mouth, next to the name" src="assets/logo-light.svg" width="380">
</picture>

Shout at a mountain in Japan, and a _yamabiko_ answers. The word is the echo. It is also the small creature that people thought was up there, saying it back.

The logo is both. It is a mountain with two peaks, and an animal with two ears. The mouth is open, and the echo goes around it.

<img src="assets/icon.svg" width="96" alt="The icon: the creature alone, on a dark background">

Below 100 pixels, use the icon.

**One red thing per picture.** It is the mouth. In the app, it is what somebody has to look at.

| File                                          | Use                                              |
| --------------------------------------------- | ------------------------------------------------ |
| `logo-light.svg`, `logo-dark.svg`             | READMEs and sites. Transparent background        |
| `icon.svg`, `icon.png`                        | Avatars and favicons                             |
| `app.svg`                                     | The icon of the app, with the space that macOS wants |
| `social.svg`, `social.png`                    | The card that appears when someone shares a link |
| `call-*.png`, `ask-*.png`, `tape-*.png`       | The app, light and dark                          |
| `film-*.gif`                                  | The app at work, in the README                   |

They live in [`docs/assets`](assets). Don't stretch the creature, change its colours or close its mouth.

## Colours

| Colour    | Hex       | Use                       |
| --------- | --------- | ------------------------- |
| Vermilion | `#E8452C` | The mouth, and little else |
| Ink       | `#0A0A0B` | The background of images  |
| Light     | `#ECEDEF` | The creature, on dark     |
| Dark      | `#15171B` | The creature, on light    |

The app has more, in [`styles.css`](../app/src/renderer/styles.css), and each one has a meaning. No colour comes without words, because not everyone sees it.

## Images

The pictures and the film are the real app, with a real server. Never edit them by hand:

```bash
make images
```

## The voice

Say it once. Say it short. Stop.

- **One idea per sentence.** If a word can go, let it go.
- **Say what is true, not what is flattering.** A tape can have a password in it, and we say so before anybody asks.
- **Repeat what the server said**, in its own words. Do not explain it away.
- **Never blame.** Not the person, and not the server.
- **Clear beats clever.** The mountain can open a page. It can't replace an instruction or an error message.
- **No hype.** No "powerful", no "seamless", no exclamation marks.

| Instead of                              | Write                                             |
| --------------------------------------- | ------------------------------------------------- |
| Oops! Something went wrong              | The server did not answer. The last thing that it said: … |
| Request executed successfully           | Answered                                          |
| Invalid input                           | items[1].cups has to be at most 12                |
| Session recording                       | Tape                                              |
| Regression detected in 1 test case      | 3 the same, 1 different                           |
