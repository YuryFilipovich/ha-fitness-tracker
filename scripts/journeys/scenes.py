# The picture on the postcard of each milestone, in the order of the route. The words are
# those of frontend/src/lib/passport/scenes.ts. A picture shows the kind of place, not the
# place itself. Run this file to write the words into the routes that are already made.
import json, pathlib
S = {
'krakow-zakopane': 'oldtown church hills lake hills mountains',
'warsaw-krakow': 'oldtown church river city castle forest church castle oldtown church forest castle',
'zakopane-gdansk': 'mountains hills church oldtown hills church fields river oldtown church lake river oldtown river castle castle harbour',
'warsaw-lisbon': 'oldtown fields hills city oldtown river castle river church hills hills castle oldtown castle church oldtown river vineyard church mountains river oldtown vineyard river sea hills church oldtown church castle mountains river castle hills harbour',
'camino-frances': 'mountains forest oldtown river vineyard vineyard church church church castle church fields church church church castle hills mountains forest lake fields hills church',
'munich-venice': 'church river mountains mountains oldtown mountains church mountains lake mountains hills vineyard river harbour',
'paris-rome': 'church castle river hills vineyard church church lake mountains ruins castle fields river oldtown river oldtown castle oldtown lake oldtown ruins',
'lands-end-john-o-groats': 'sea sea church castle hills hills ruins river castle church castle river river city castle hills forest castle hills river river castle hills river mountains lake river sea harbour sea',
'route-66': 'city river fields city river fields hills fields fields city city fields fields desert fields desert church desert desert desert desert forest mountains desert desert desert desert desert desert hills sea',
'tokyo-kyoto': 'city city harbour sea castle lake temple temple hills castle river city castle castle harbour temple temple lake temple',
'around-the-world': 'harbour castle castle city river church mountains fields sea harbour ruins harbour harbour castle church river castle mountains ruins mosque mosque city mosque mountains sea river hills mosque city desert steppe desert mosque mosque mosque steppe steppe mountains steppe mountains vineyard desert desert desert river temple temple temple river temple city sea river hills desert mountains desert mountains fields river city city city river city city sea harbour',
}
if __name__ == '__main__':
    for name, words in S.items():
        file = pathlib.Path(__file__).parents[2] / 'backend/internal/journey/routes' / name / 'route.json'
        text = file.read_text()
        route = json.loads(text)
        words = words.split()
        assert len(words) == len(route['stops']), (name, len(words), len(route['stops']))
        for stop, scene in zip(route['stops'], words):
            stop['scene'] = scene
        file.write_text(json.dumps(route, ensure_ascii=False, indent=1) + ('\n' if text.endswith('\n') else ''))
