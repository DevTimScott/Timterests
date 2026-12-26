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

## Settings

The script, `scripts/shots.sh`, knows nothing about this site. Everything specific to it is in `scripts/shots.env`:

| Setting       | What it is                                                           | If left out            |
| ------------- | -------------------------------------------------------------------- | ---------------------- |
| `SHOTS_URL`   | Where the site runs                                                  | Required               |
| `SHOTS_START` | The command that starts the site                                     | Uses one already up    |
| `SHOTS_PAGES` | Pages to shoot, separated by spaces                                  | Just the home page     |
| `SHOTS_SIZES` | Sizes to shoot, as `name:widthxheight`, separated by spaces          | The three sizes above  |
| `SHOTS_OUT`   | Folder for the pictures                                              | `shots`                |
| `SHOTS_WAIT`  | Seconds to wait for the site to start                                | `30`                   |
| `CHROME`      | Where Chrome is installed                                            | The usual place on Mac |

Any other line in the file is passed to the site as an environment variable, which is how this one gets its port and sample content.

To change something for one run, set it before the command:

```bash
SHOTS_PAGES="/ /projects" make shots
```

## Use it in another project

Copy `scripts/shots.sh` as it is, and write a `scripts/shots.env` for that project. Run it from the project's main folder with `./scripts/shots.sh`. Add `shots/` to its `.gitignore`.

A plain HTML site:

```bash
SHOTS_START=python3 -m http.server 18099
SHOTS_URL=http://127.0.0.1:18099
```

React with Vite:

```bash
SHOTS_START=npm run dev -- --port 18099 --strictPort
SHOTS_URL=http://localhost:18099
SHOTS_PAGES=/ /settings
```

Django:

```bash
SHOTS_START=python manage.py runserver 18099
SHOTS_URL=http://127.0.0.1:18099
SHOTS_PAGES=/ /accounts/login/
```

A site that's already running needs only `SHOTS_URL`. Pages behind a login aren't supported. On phone shots, JavaScript that measures the window sees about 500px, because Chrome won't open one narrower. CSS sees the real 390px.

## If something goes wrong

- **"Google Chrome not found"**: install Chrome, or set `CHROME` to where it lives.
- **"Something is already running"**: stop the other program, or change the port in `scripts/shots.env`, in both `SHOTS_URL` and `PORT`.
- **"Nothing is running"**: `SHOTS_START` is empty, so start the site yourself first.
- **"The site didn't start"**: the message is followed by the site's own log, which says why. If the site is just slow to start, raise `SHOTS_WAIT`.
- **A page looks blank or half drawn**: each shot waits up to 15 seconds for the page. A page that is still loading after that is shot as it is.
