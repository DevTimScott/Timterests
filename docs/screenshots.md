# Screenshots

`make shots` takes a picture of every main page so you can check how the site looks without opening a browser or deploying anything.

## What you need

- Google Chrome installed in the usual place (`/Applications/Google Chrome.app`).
- Nothing else running on port 18099.

You don't need AWS, a `.env` file or an internet connection. The site runs from sample content on your own machine.

## Run it

```bash
make shots
```

It takes about a minute. It builds the site, starts it, takes the pictures, then shuts the site down again. When it finishes, the pictures are in the `shots/` folder. Git ignores that folder, so screenshots never end up in a commit.

## What you get

Each page is shot at three sizes, in both light and dark mode:

| Size    | Width  | Like                       |
| ------- | ------ | -------------------------- |
| phone   | 390px  | an iPhone                  |
| desktop | 1440px | a laptop or normal monitor |
| wide    | 3440px | an ultra-wide monitor      |

Files are named `<page>-<size>-<mode>.png`. For example, `projects-phone-dark.png` is the Projects page on a phone in dark mode, and `home-desktop-light.png` is the home page on a laptop in light mode.

The pages shot are Home, Articles, one article, Projects, one project, Reading List and About.

## Changing what it shoots

Set these before the command to change what it does:

| Setting         | What it does                                       | Example                                  |
| --------------- | -------------------------------------------------- | ---------------------------------------- |
| `SHOTS_CONTENT` | Use your own content folder instead of the samples | `SHOTS_CONTENT=local-content make shots` |
| `SHOTS_PAGES`   | Shoot only these pages, separated by spaces        | `SHOTS_PAGES="/ /about" make shots`      |
| `SHOTS_PORT`    | Run the site on another port if 18099 is taken     | `SHOTS_PORT=18100 make shots`            |
| `CHROME`        | Point at Chrome if it's installed somewhere else   | `CHROME=/path/to/chrome make shots`      |

The content folder is copied before the site starts, so nothing in it changes. Every section is shown, even ones set to admin-only on the live site.

## If something goes wrong

- **"Google Chrome not found"**: install Chrome, or set `CHROME` to where it lives.
- **"Something is already running on port 18099"**: stop the other program, or pick another port with `SHOTS_PORT`.
- **"The site didn't start"**: the message is followed by the site's own log, which says why. Usually it's a build error, so run `make build` and fix what it reports.
- **A page looks blank or half drawn**: each shot waits up to 15 seconds for the page. A page that is still loading after that is shot as it is.
