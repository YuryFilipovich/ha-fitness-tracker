# How the journeys are made

These scripts prepare the routes in `backend/internal/journey/routes`. The app never runs them, and nobody needs them to install it. They are here because the data they produce comes from OpenStreetMap, so that everyone can see how it was made and make it again.

They need Python 3.13 with `pyarrow`, `duckdb`, `shapely`, `pyproj`, `numpy` and `scipy`, and about 15 GB of free space. Run them in an empty folder:

```sh
S=/path/to/scripts/journeys
mkdir -p work cache ne out
for f in land minor_islands lakes lakes_europe rivers_lake_centerlines rivers_europe admin_0_boundary_lines_land admin_1_states_provinces_lines admin_0_countries; do
  curl -fo ne/ne_10m_$f.geojson https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_10m_$f.geojson
done
python3 $S/places.py                                              # towns and villages
python3 $S/index.py theme=transportation/type=segment work/seg.json  # where in the files each region is
for t in water land land_use; do python3 $S/index.py theme=base/type=$t work/$t.json; done
python3 $S/check.py                                               # finds the towns of vias.py on the map
python3 $S/route.py krakow-zakopane                               # walks from town to town
python3 $S/map.py out krakow-zakopane                             # writes the files for the app
# around the world: in parts, and the map in eighths, because all at once needs a lot of memory
python3 $S/route.py $(python3 $S/around.py)
for i in 1 2 3 4 5 6 7 8; do MAP_PART=$i/8 python3 $S/map.py out around-the-world; done
python3 $S/world.py out                                           # the map of the whole earth, for own routes
$S/pack.sh out /path/to/backend/internal/journey/routes
```

- `vias.py` has the towns each route goes through, `texts.py` what is said about them, and `SOURCES.md` where that comes from. `scenes.py` has the picture on each milestone's postcard.
- `around.py` has the towns of the way around the world and where a ship takes over. Crossings add no distance.
- `route.py` finds the way between two towns on OpenStreetMap's roads and paths. It prefers quiet ones, uses main roads only where there is no other way, never motorways, and avoids what is closed to people on foot. The distance is the sum of all pieces of road, measured on the WGS84 ellipsoid.
- `map.py` straightens curves by up to 25 m to keep the files small, but every point keeps its distance along the real road. So the marker is right although the drawn line is a little shorter.
- `world.py` makes the map of the whole earth in squares of 10 degrees. Coasts can be a few hundred metres off.

The Overture release is written in the scripts. Only the latest releases stay available, so use the current one from [docs.overturemaps.org](https://docs.overturemaps.org).
