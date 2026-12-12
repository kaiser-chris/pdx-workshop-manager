# Overview

**pdx-workshop-manager** is a tool to publish paradox mods,
to the steam workshop in repeatable and configurable way.

There are both **Windows** and **Linux** builds. If requested a **MacOSX** build can be added.

**Thanks to [nnnn20430](https://github.com/nnnn20430) for creating a go based wrapper of the original steamworks API.**

![Title Icon](github_icon_readme.jpg)

## Contents

* [Supported Games](#supported-games)
* [How does it work?](#how-does-it-work)
* [Configuration](#configuration)
    * [Attributes](#attributes)
    * [Example](#example-json-config)
* [Change Notes](#adding-workshop-change-notes)
* [Usage](#usage)

## Status

[![GitHub Release](https://img.shields.io/github/v/release/kaiser-chris/pdx-workshop-manager?display_name=release&label=Current%20Version&color=blue)](https://github.com/kaiser-chris/pdx-workshop-manager/releases)

## Supported Games
- [Victoria 3](https://store.steampowered.com/app/529340/Victoria_3/)
- [Europa Universalis V](https://store.steampowered.com/app/3450310/Europa_Universalis_V/)
- [Crusader Kings III](https://store.steampowered.com/app/1158310/Crusader_Kings_III/)

## How does it work?

The tool will parse the mod metadata of either a provided configured mod
or each configured mod and then publish the mod to the steam workshop.

The metadata file depends on the game:

| Game                                  | Metadata file                                    |
|---------------------------------------|--------------------------------------------------|
| Victoria 3, Europa Universalis V      | `.metadata/metadata.json` in the mod directory   |
| Crusader Kings III                    | `descriptor.mod` in the mod directory ([format](https://ck3.paradoxwikis.com/Mod_structure#The_.mod_files)) |

For **Crusader Kings III** the `name`, `version` and `tags` are read from the `descriptor.mod`.
The workshop id is stored there as `remote_file_id`:
- If `remote_file_id` is set, it is used as the workshop id (it takes precedence over the configured `id`, which is updated to match)
- If it is not set, the configured `id` is used, or a new workshop item is created when the `id` is `0`, and the id is then written into the `descriptor.mod` before uploading

It supports the following features:
- Updating the workshop **name** for different languages based on configuration or the mod metadata
- Updating the workshop **tags** based on the tags in the mod metadata
- Updating the workshop **description** for different languages based on configured files
- Updating the workshop **thumbnail**
- Adding a **change note** to workshop update based on a configured directory

## Configuration

The tool is configured using a json file.

### Attributes

- **REQUIRED** `game` steam app id of the game to upload for (`529340` Victoria 3, `3450310` Europa Universalis V, `1158310` Crusader Kings III)
- **REQUIRED** `mods`a list of mods that can be uploaded
- **REQUIRED** `id` id of the mod to upload, if kept `0` it will create the mod on the first upload and replace the id with the newly created one
- **REQUIRED** `directory` location of the mod, either a relative path from the executable or an absolute path
- **OPTIONAL** `thumbnail` thumbnail file located in the mod directory (defaults to `thumbnail.png`)
- **OPTIONAL** `names` map of steam [api language code](https://partner.steamgames.com/doc/store/localization/languages) to localized mod names (defaults to the name defined in the mod metadata)
- **OPTIONAL** `descriptions` map of steam [api language code](https://partner.steamgames.com/doc/store/localization/languages) to file containing the localized steam description bbcode
- **OPTIONAL** `change-note-directory` directory containing files with version based change notes (see [change notes](#adding-workshop-change-notes))

### Example JSON config

```json
{
  "game": 529340,
  "mods": [
    {
      "id": 0,
      "directory": "/Path/To/Mod",
      "thumbnail": "thumbnail.png",
      "names": {
        "english": "Your mod name"
      },
      "descriptions": {
        "english": "/Path/To/Bbcode/File/STEAM_PAGE.bbcode"
      },
      "change-note-directory": "/Path/To/Change/Note/Directory"
    }
  ]
}
```

## Adding Workshop Change Notes

The application will try to add change notes if a `change-note-directory` is defined.

It does this by reading the `version` attribute from the mod metadata and adding a `.bbcode` at the end.

So if a mod has the version `1.0.1` it will try to find a file called `1.0.1.bbcode` in the change note directory.

> **NOTE** The upload will **not** fail if there is no corresponding change note,
> but just warn about it in the console output.

## Usage

First download the latest release from the Releases page of the repository:

- https://github.com/kaiser-chris/pdx-workshop-manager/releases

> The ZIP may be marked as a *Virus*.
> This is a **false positive**!
>
> If you do not trust this, then you can [build](#how-to-build) it yourself.

### Graphical UI

Download the GUI version and after unzipping it simply run the provided executable.

The application will open a new browser window with the GUI.

It will allow you to set up mods to be uploaded and do the upload. **Make sure to save your changes before clicking upload.**

![GUI Screenshot](gui-screenshot.png)

> **NOTE** If no browser window opens, you can find a link to the GUI in the command line window.

### Command Line

Then, after configuration it, you can run the application by double-clicking,
or running it in the terminal like this:

```
.\pdx-workshop-manager.exe
```

By default, the application expects the config file to be in the same folder as the executable
and will upload **all** mods configured in it. 

> **NOTE** You need to have steam running and be logged in for the tool to work!

All optional commands can be found in the help dialog. Help dialog (`.\pdx-workshop-manager.exe -h`):

```
Usage of pdx-workshop-manager:
  -config string
    	Path to the config file (default "manager-config.json")
  -mod uint
    	Configured workshop mod id or 0 for all mods (default 0)
```

## How To Build

First download and install the Go SDK:

- https://go.dev/doc/install

Next, download the steamworks SDK:

- https://partner.steamgames.com/doc/sdk

Unzip and place the steamworks SDK into the project folder (the `sdk` folder should be in the project root).

Finally, you can run `go build` to create the command line tool version.
Or, you can run `go build -tags gui` to create the gui version.

### Makefile
Alternatively, there is a Makefile in the project to build both command line and GUI versions. For both Windows and Linux.

The resulting release versions can be found in the `dist` folder.