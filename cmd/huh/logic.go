package main

import "log"

func PrepareHelmEntries(releases []ReleaseInfo, config *AppConfig) ([]HelmEntry, error) {
	entries := make([]HelmEntry, 0, len(releases))

	for _, r := range releases {
		entry := HelmEntry{
			Release: r,
			Config: HelmEntryConfig{
				// set as unknown by default, will be updated below if known or ignored
				IsKnown:   false,
				IsIgnored: false,
			},
		}

		// if entry is ignored in config, mark as ignored and do nothing else
		if _, ok := config.Ignored[r.Identifier()]; ok {
			entry.Config.IsIgnored = true
		} else {
			// if release is described in config as known
			if ahid, ok := config.Known[r.Identifier()]; ok {
				// and it's not the placeholder value
				if ahid != "" && ahid != "CHANGE_ME" {
					// then mark as known and parse the AHHelmID from the string
					entry.Config.IsKnown = true
					id, err := AHHelmIDFromString(ahid)
					if err != nil {
						return nil, err
					}
					entry.Config.AHHelmID = id
				}
			}

			// if release is not yet marked as known (not in config), then attempt to check metadata of release
			if !entry.Config.IsKnown {
				// if the release description contains an AHID
				if discovered, ok := r.GetGetAHHelmIDFromDescription(); ok {
					entry.Config.IsKnown = true
					entry.Config.AHHelmID = discovered
				}
			}

			// if anything set release as known, proceed to fetch info from ArtifactHub
			if entry.Config.IsKnown {
				chartInfo, err := FetchAHHelmInfo(entry.Config.AHHelmID)
				if err != nil {
					log.Printf("Error fetching info about %s: %s", entry.Config.AHHelmID, err)
					continue
					//return nil, err
				}
				entry.Chart = chartInfo
			}
		}

		entry.CalculateActionsNeeded()
		entries = append(entries, entry)
	}

	return entries, nil
}
