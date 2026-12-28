# go_strava_challenges

> [!TIP] 
> I rewrote my old project [Strava secret challenges getter](https://github.com/dominikbulaj/strava_challenges_fetcher) in Go

Simple Go program that checks for new Strava challenges. Since challenges are available not only via slug (e.g. https://www.strava.com/challenges/HOKA-ONE-ONE-Run-Valencia) but also via unique id (https://www.strava.com/challenges/1594) we're able to look for "secret challenges" (not all are visible in all regions, but you can join any!).

After successfully fetching challenge data - next id is stored locally in `next_id.txt`. Thanks to that next run won't go through already fetched URLs.

## Building
You need to build from source before running it. 

To do this - run `go build` in root folder to create new binary. The program will be named `challenges` and should be executable.

# Usage
> [!NOTE] 
> Make sure `challenges` file is executable

Execute command in any *nix shell: 
```shell
./challenges
```

> [!NOTE] 
> On first run it will create `last_id.txt` file with default value

#  Example output
```shell
2026/12/28 16:36:20 INFO Checking challenges from 10296 to 10315:

https://www.strava.com/challenges/10299 - End Strong, Start Stronger
https://www.strava.com/challenges/10300 - Get Fueled by The Feed

2026/12/28 16:36:31 INFO Done! Found 2 new challenges.
```


---
> [!IMPORTANT]
> I'm not affiliated or effected with [Strava](https://github.com/strava). I just thought I can share simple solution I have been looking for for a few months.

---

## License
MIT
