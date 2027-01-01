# Archives

[Documentation](README.md) · [Italiano](../it/archives.md)

![The disks page](../img/screenshot/en/disks-light.png)

The **Disks** page holds the disks and other archives where you keep the torrents removed from the clients: name, kind (HDD, SSD, NVMe, USB, NAS, Tape, Cloud, Other), **serial number**, model, capacity, location and notes, with how much of each disk your archived torrents fill. A move is recorded on a torrent with its disk and folder, from the torrent details or when bookrr asks where a removed release went.

## QR codes on the disks

Every physical disk has its own page with the torrents archived on it, searchable by name, folder and notes. From the QR icon you print a label with the QR code of that page: scan it with your phone and you see what is on the disk you are holding.

| | |
|---|---|
| ![Disk page](../img/screenshot/en/disk-archives-light.png) | ![On a phone](../img/screenshot/en/mobile-light.png) |

In the QR code window you set the **address of bookrr on your network** (e.g. `http://192.168.1.10:8080`): the one other devices use, useful when the container is in a Docker network. It is saved for every disk. **Label PNG** downloads the 80×50 mm label for label printers: black and white, with name, kind, capacity and model, serial number and QR code, at 300 dpi (945×591 px, with the resolution written in the file, so apps that read it print it at the right size). The window shows a preview. *QR SVG* and *QR PNG* download just the QR code.

## SMART data

*Import from SMART* reads the SMART report of a disk and creates the disk, or updates the one with the same serial number (the button on a disk's card updates that disk). Accepted formats:

- `smartctl -a /dev/sdX` or `smartctl -x /dev/sdX` (SATA, NVMe, SAS);
- `smartctl -a -j /dev/sdX` (JSON);
- the text copied from CrystalDiskInfo (*Edit → Copy*).

Model, serial number, capacity, kind (HDD/SSD/NVMe), firmware, SMART health and power-on hours are copied, with the date of the read; name, location and notes stay as you set them, and a kind like `USB` or `NAS` is not overwritten.

From a script, send the report as it is:

```bash
sudo smartctl -a -j /dev/sdb | curl -X POST --data-binary @- -H "Content-Type: text/plain" \
  "http://bookrr:8080/api/disks/smart?label=Archive%2003"
```

| Parameter | Notes |
|---|---|
| `id` | update the disk with this id instead of looking it up by serial number |
| `new=1` | always create a new disk |
| `label` | name of the disk when created (default: the model) |
| `dryRun=1` | show the result without saving |

Without `id` or `new=1`, a report with no serial number is refused.

## Cloud archives on S3

An archive of kind **Cloud** can be linked to an S3 bucket: in **Disks → New disk** choose *Cloud*, turn on *Link an S3 bucket* and fill in:

| Field | Notes |
|---|---|
| Service | *Scaleway Object Storage* (pick the region: `fr-par`, `nl-ams`, `pl-waw`) or *Other S3 service* with endpoint and region (AWS, MinIO, Backblaze B2, Cloudflare R2, Wasabi…) |
| Bucket | the name only, e.g. `my-releases` |
| Folder | optional: reads only this folder of the bucket (e.g. `releases/`) |
| Access key / Secret key | the API key; the secret key is never shown again |

The link is **read-only**: bookrr only uses the list of files (`ListObjectsV2`); it doesn't download, write or delete anything. Still, use a key that can only read: on Scaleway create an IAM application with the **ObjectStorageReadOnly** permission on the bucket's project, and generate the API key with that project as *preferred project*. *Test connection* checks the key by reading the first page of the bucket.

```mermaid
flowchart TD
  A[Read the bucket: every hour or Read the bucket] --> B{Folder or file named like a torrent?}
  B -- yes --> C[Recorded as moved to the archive, s3://bucket/…]
  C --> D[Open alert of that torrent closed]
  B -- no --> E[Listed under Unrecognized in the bucket]
  E --> F[Add: becomes a torrent archived there]
  G[A release disappears from the bucket] --> H{On a client, another disk or adopted?}
  H -- no --> I[Alert: Removed from the archive]
  H -- yes --> J[Nothing to do]
```

After saving, every hour (`BOOKRR_S3_SCAN_INTERVAL`) or with *Read the bucket*:

- every **folder or file named like a torrent** (the name qBittorrent gives it), at any depth (`Movies/Some.Release/` as well as `Some.Release/`), is recorded as **moved to the archive**, with the path `s3://bucket/…`; if the torrent had an open alert, it is closed;
- if you move a release there before removing it from the client, the removal opens no alert (as for the moves recorded by hand);
- if a release disappears from the bucket and is on no client, on no other disk and not adopted, an alert opens ("Removed from *archive name*");
- what matches no torrent shows on the archive's page, under *Unrecognized in the bucket*: *Add* turns it into a torrent (named as in the bucket) archived there, and with UNIT3D configured bookrr looks up its hash on the tracker.

The moves found in the bucket update by themselves and can't be deleted by hand; if you record the same torrent on the same archive by hand, your record wins. Changing bucket, endpoint or folder forgets what was found in the old bucket, without alerts. An unreachable bucket changes nothing: the error shows on the archive's card.

## Reading a disk listing

When you move torrents to a disk by hand, bookrr can find them on it for you and take them off the clients, Radarr and Sonarr, without mistakes. On the disk's page (or with the 🔍 icon on its card) choose **Read a listing**, then paste the list of the disk's files printed on the computer it is plugged into:

| System | Command |
|---|---|
| Linux | `find /mnt/disk -type f -printf '%s %P\n'` (best), `ls -lR /mnt/disk` |
| macOS | `ls -lR /Volumes/Disk` |
| Windows | `dir /s D:\` or, in PowerShell, `Get-ChildItem -Recurse D:\` |

Lists without sizes (`find`, `dir /s /b`, `ls -R`) work too, but then bookrr can't tell whether a copy is complete. `ls -lh` sizes are compared with the rounding they have. The optional *Folder on the disk* is put before the paths found, when you listed one folder of the disk rather than all of it.

![Reading a listing](../img/screenshot/en/disk-listing-light.png)

Nothing changes until you confirm. A torrent is recognized:

- by its **name**: a folder or file named like the torrent (as for the S3 buckets), or like the content inside its .torrent file: the title of an upload on the tracker is not the name of its folder. The extension of a video doesn't count, so the torrent of one file `Film.2017.mkv` is found in the folder `Film.2017`;
- by its **files**, when they were renamed, for example copied from the library of Radarr or Sonarr after an import with a hardlink: a file on the disk with the exact size in bytes of one of the torrent's files is that file. bookrr reads the files of the torrents still on a client (once: they never change); the files under 50 MB (nfo, samples, subtitles) don't count. A torrent on no client (known from the tracker, under its title, or added by hand) is found by the files of its .torrent file, or else by its size: a file of exactly that size is its file, unless the size was written by hand. It needs a listing with sizes;
- **through Radarr**, for the films no longer on a client: the file of the film in Radarr with the same size, and its torrent from Radarr's history.

Your **uploads on the tracker** are looked for too, also those not in bookrr yet (*Not in bookrr* in the list of torrents): when you confirm, they are added to bookrr. A torrent is **one row**: when the same copy on the disk is the upload and another torrent of bookrr on no client (added by hand or imported, under the name of its folder), the row is the upload and the other one is **merged** into it when you confirm, with its archives, adoptions and notes. Reading the listing again merges the duplicates made before. A torrent that is on a client with another hash is never merged: those are two torrents.

For each one you see:

- the **check of the size**: *Complete* (same size as the torrent; recognized by its files, every big file of the torrent is there; for a size written by hand, such as *58.3 GB*, within its last digit), *Incomplete* (smaller: data is missing, it can't be ticked), *Larger* (other files beside it?) or *Size unknown*. Only the complete ones are ticked at first; shift-click ticks a range;
- the **clients** it is on, whether it is already archived on this disk;
- with Radarr, the **film** it brought in; with Sonarr, the **episodes**.

What holds no torrent is listed under *Not recognized*. When you press **Archive**, for each torrent ticked, in this order:

1. it is recorded as **archived on the disk**, with its path (an open alert is closed);
2. it is **removed from every client** it is on, keeping or deleting the files: you choose every time, there is no default;
3. **Radarr**: the film is deleted with its files, without adding it to the import exclusions. If Radarr has another file of the film now (upgraded since), the film is left as it is;
4. **Sonarr**: the episode files that came from the torrent are deleted and those episodes are no longer monitored, so Sonarr doesn't download them again; when no file of the series is left, the series is deleted. Episodes upgraded since are left as they are.

If the removal from a client fails, Radarr and Sonarr are not touched for that torrent. At the end a summary shows what was done for each torrent. The listing is read again when you confirm, so a torrent whose copy is incomplete is never touched.

The film or the episodes are found through the **history of Radarr and Sonarr**, where the download of a qBittorrent torrent has its hash; Radarr also looks at the name of the film's file (`sceneName`, original path) and then at its **size**: a film imported by hand, from a file named otherwise (your own remux, say), is found when its file has the exact size of a big file of the torrent on the disk. When bookrr finds nothing, or the wrong film, *Link to a film of Radarr…* (or *change*) on the torrent searches Radarr's library by title: the film you choose is the one deleted. The film and the series open in Radarr and Sonarr with a click; when bookrr reaches them at an address the browser can't open (e.g. `http://radarr:7878` in Docker), set their *address in the browser* (`BOOKRR_RADARR_LINK_URL`, `BOOKRR_SONARR_LINK_URL`). Radarr and Sonarr are set in **Settings → Radarr / Sonarr** (address and API key, from *Settings → General* of each), or with `BOOKRR_RADARR_URL`, `BOOKRR_RADARR_API_KEY`, `BOOKRR_SONARR_URL` and `BOOKRR_SONARR_API_KEY`.

## Archived films and seasons in Scrob and Yamtrack

bookrr can keep in a list of [Scrob](https://github.com/ellite/scrob), of [Yamtrack](https://github.com/FuzzyGrim/Yamtrack) or of both the films and the single seasons of TV series with at least one archived copy, so there you see what you have on your disks. Set address (the one you open in the browser) and key in **Settings → Archived lists** and press **Test**:

| Program | Key | Variables |
|---|---|---|
| Scrob | the API key, in *Connections → API Key* | `BOOKRR_SCROB_URL`, `BOOKRR_SCROB_API_KEY` |
| Yamtrack | the token, in *Settings → Integrations*; its API is off until you start Yamtrack with `API_ENABLED=True` | `BOOKRR_YAMTRACK_URL`, `BOOKRR_YAMTRACK_API_KEY` |

Each program has its own list, which you start and stop on its own; if one does not answer the other goes on.

1. **Preview** shows the films and seasons it would add, those already in the list, those it would remove and the archived torrents left out, each with its reason. It changes nothing, in bookrr or in the program.
2. **Create the list and start** (or **Start**, if the list is already there) confirms it: only from here on bookrr writes to the program. Those already archived enter too, one at a time.
3. From then on the list follows the archives: a film or a season enters within a minute or so of being archived and leaves when its last archived copy does. Every hour the list is checked again, and if the program does not answer bookrr tries again after 5 minutes. **Stop** sends nothing more and leaves the list as it is.

![Settings → Archived lists](../img/screenshot/en/film-lists-light.png)

What to know:

- **Which titles**: the film or the series is the one of your upload on the [tracker](tracker.md) with the same hash (its TMDB id; a category like *Movie* or *Film* makes it a film), also when the upload is no longer there. For the others, type the **TMDB id** of the film or of the series in the torrent details: it also corrects a wrong one. Two copies of the same title are one entry.
- **Seasons**: each season enters on its own, never the whole series. Its number is read from the name of the torrent, or of the upload (`S02`, *Season 2*); a pack (`S01-S03`) counts for each of its seasons. Single episodes, and series with no season in the name, stay out: the preview lists them with the reason.
- **A list started with the films alone**, before version 1.6.0, goes on as it was: the seasons wait until you open the preview and press **Add the seasons too**.
- **What Yamtrack does not know**: its lists take only the films and the seasons it already has, those you or another of its users added. The others are **skipped**, and enter by themselves once you add them to Yamtrack. With *Add what is missing to Yamtrack* (`BOOKRR_YAMTRACK_PLANNING=true`) bookrr adds them itself to yours as *Planning*, and with a season also its series if you don't have it; they stay there even after they leave the list. Scrob looks for what it is missing on TMDB by itself.
- **The list** is called *Archiviati* (change it with *Name of the list* or `BOOKRR_ARCHIVED_LIST`: it is the same for both) and only you see it. If you already have a list with that name, bookrr uses it. With a new name, or a new address, nothing is sent until you confirm again; the old list stays.
- **bookrr removes only the films and seasons it added.** Those you put in the list by hand stay, even once no longer archived. An archived title you delete from the list comes back: to keep it out, stop the list. For the same reason leave off, on this list, Scrob's automatic removal of what you have watched.
- **What you have watched is never changed**: a film or a season you already have in Yamtrack keeps its state, and Scrob's watchlist is not touched.
- **Yamtrack's API is still in development** and may change with a new version: bookrr was tried with Yamtrack 0.27. If it stops answering as expected, the error is shown next to the list and nothing is removed.

## CSV import

In **Torrents → Import** you load (or paste) a CSV file with many torrents already moved to disk. Separator `;`, `,` or tab, first row with the headers (there is a template to download):

| Column | Notes |
|---|---|
| `Name` | required |
| `Hash` | optional, 40 or 64 hex characters |
| `Size` | `12.5 GB`, `1.5 TB`, bytes… |
| `Tags` | comma separated |
| `Personal Release` | yes/no; when empty, the switch in the window applies |
| `Notes` | |
| `Disk` | name or serial number of a disk already in bookrr; when empty, the disk chosen in the window applies |
| `Path`, `Archive notes` | at least the disk or the path is needed |
| `Adopted by` | name of an adopter already in bookrr |

The Italian headers of older files work too (`Nome`, `Dimensione`, `Tag`, `Note`, `Disco`, `Percorso`, `Note archivio`, `Adottato da`), and so does `sì`/`no`.

Every row is checked before the import, by the server too (hash already known, repeated in the file…). The import is all or nothing: if a row is wrong nothing is written. The **Add** form and the import share the same code (`POST /api/torrents` and `POST /api/torrents/import` with the same fields), so the saved data is the same. With a tracker configured, torrents imported without a hash are looked up on it (see [Tracker](tracker.md#hash-lookup)).
