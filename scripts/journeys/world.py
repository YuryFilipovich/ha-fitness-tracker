# the map of the whole earth for routes without one of their own: a simple one of everything, and pieces of 10 degrees
import json,math,os,re,shutil,sys,numpy as np,shapely,pyarrow as pa
src=open(os.path.join(os.path.dirname(os.path.abspath(__file__)),'map.py')).read()
OUT=sys.argv[1]; sys.argv=sys.argv[:2]  # map.py's own work starts with the second argument
exec(compile(src,'map.py','exec'))
STEP=10
F=lambda n:json.load(open(f'ne/{n}.geojson'))['features']
G=lambda f:shapely.make_valid(shapely.from_geojson(json.dumps(f['geometry']))) if f['geometry'] else shapely.Point()
def read(names,most=99): return [(G(f),f['properties'].get('scalerank') or 0) for n in names for f in F(n) if (f['properties'].get('scalerank') or 0)<=most]
KINDS={'land':read(['ne_10m_land','ne_10m_minor_islands']),'lakes':read(['ne_10m_lakes','ne_10m_lakes_europe']),
       'rivers':read(['ne_10m_rivers_lake_centerlines','ne_10m_rivers_europe']),'borders':read(['ne_10m_admin_0_boundary_lines_land'])}
def part(box,tol,rank):
    o={}
    for k,list_ in KINDS.items():
        out=[]
        for g,r in list_:
            if k in('lakes','rivers') and r>rank or not g.intersects(box): continue
            g=g.intersection(box) if box is not WHOLE else g
            g=shapely.make_valid(g.simplify(tol))
            if k in('land','lakes'):
                out+=[[enc(x.coords,1000) for x in rings(p) if shapely.Polygon(x).area>(tol*4)**2] for p in polys(g) if p.area>(tol*4)**2]
            else: out+=[enc(x.coords,1000) for x in lines(g) if x.length>tol*8]
        o[k]=out
    return o
WHOLE=shapely.box(-180,-85,180,85)
d=f'{OUT}/world'; shutil.rmtree(d,ignore_errors=True); os.makedirs(d)
W=part(WHOLE,.03,2)
W['countries']=[[f['properties']['NAME_EN'],round(f['properties']['LABEL_X'],2),round(f['properties']['LABEL_Y'],2)] for f in sorted(F('ne_10m_admin_0_countries'),key=lambda f:-G(f).area) if G(f).area>.3 and f['properties']['TYPE'] not in ('Lease','Indeterminate')]
allp=sorted((p for p in places([-180,-85,180,85]) if p[4]>=5000),key=lambda p:-p[4]); near=[]
for p in allp:
    if len(near)>=250: break
    if all(math.hypot((p[0]-n[0])*math.cos(math.radians(p[1])),p[1]-n[1])>3.5 for n in near): near.append(p)
W['cities']=[[round(p[0],2),round(p[1],2),p[2],p[4]] for p in near]
W['step']=STEP; W['cells']=[]
size=0
for i in range(-180//STEP,180//STEP):
    for j in range(-9,9):
        x,y=i*STEP,j*STEP
        P=part(shapely.box(max(-180,x-.02),max(-85,y-.02),min(180,x+STEP+.02),min(85,y+STEP+.02)),.004,9)
        if not P['land']: continue
        P['cities']=[[round(p[0],3),round(p[1],3),p[2],p[4]] for p in allp if x<=p[0]<x+STEP and y<=p[1]<y+STEP][:150]
        s=json.dumps(P,ensure_ascii=False,separators=(',',':')); size+=len(s); open(f'{d}/{i}_{j}.json','w').write(s); W['cells'].append(f'{i}_{j}')
s=json.dumps(W,ensure_ascii=False,separators=(',',':')); open(f'{d}/way.json','w').write(s)
print('world',len(s)//1000,'KB,',len(W['cells']),'pieces',size//1000,'KB')
