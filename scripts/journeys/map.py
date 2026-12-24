# makes the app's files for one route from its roads: route.json, way.json, and map pieces
import json,os,math,unicodedata,shutil,time,numpy as np,shapely,pyarrow as pa,pyarrow.parquet as pq,pyarrow.compute as pc,pyarrow.fs as fs,concurrent.futures as cf
from shapely.strtree import STRtree
from pyproj import Geod
from texts import T
from scenes import S
geod=Geod(ellps='WGS84'); s3=fs.S3FileSystem(anonymous=True,region='us-west-2')
V=json.load(open('work/vias.json')); OUT=sys.argv[1]
HALF=10_000      # metres of map on either side of the way
CELL=(0.5,0.35)  # degrees
KEEP={'water':['subtype','class','names','is_intermittent'],'land':['subtype','class'],'land_use':['subtype','class'],'segment':['subtype','class']}
WANT={'water':lambda t:pc.and_(pc.is_in(t['subtype'],pa.array(['river','canal','lake','reservoir','water','ocean','pond','human_made'])),pc.is_in(t['class'],pa.array(['river','canal','lake','reservoir','water','ocean','lagoon','oxbow','sea','bay','strait']))),
 'land':lambda t:pc.equal(t['subtype'],'forest'),
 'land_use':lambda t:pc.is_in(t['class'],pa.array(['residential','forest','industrial','commercial','retail'])),
 'segment':lambda t:pc.is_in(t['class'],pa.array(['motorway','trunk','primary','secondary']))}
TH={'water':'base/type=water','land':'base/type=land','land_use':'base/type=land_use','segment':'transportation/type=segment'}
IDX={k:json.load(open('work/%s.json'%('seg' if k=='segment' else k))) for k in KEEP}
def osm(src): return not any(s['dataset']!='OpenStreetMap' for s in src or [] if not s.get('property'))
def load(a):
    kind,o=a; fn='cache/%s-%s-%d.parquet'%(kind,o[0].split('part-')[1][:5],o[1])
    if os.path.exists(fn): return pq.read_table(fn)
    for k in range(5):
        try: t=pq.ParquetFile(s3.open_input_file(o[0]),pre_buffer=True).read_row_group(o[1],columns=['geometry','sources']+KEEP[kind]); break
        except Exception:
            if k==4: raise
            time.sleep(2)
    t=t.filter(WANT[kind](t))
    if t.num_rows: t=t.filter(pa.array([osm(s) for s in t['sources'].to_pylist()]))
    t=t.drop(['sources']); pq.write_table(t,fn+'.%d'%os.getpid()); os.replace(fn+'.%d'%os.getpid(),fn); return t
def enc(xy,q):
    a=np.round(np.asarray(xy)*q).astype(np.int64); keep=np.r_[True,np.any(a[1:]!=a[:-1],axis=1)]; a=a[keep]
    return np.vstack([a[:1],np.diff(a,axis=0)]).ravel().tolist()
def lines(g):
    g=[x for x in shapely.get_parts(shapely.get_parts(np.atleast_1d(g))) ]
    return [x for x in g if x.geom_type=='LineString' and len(x.coords)>1]
def polys(g): return [x for x in shapely.get_parts(shapely.get_parts(np.atleast_1d(g))) if x.geom_type=='Polygon' and not x.is_empty]
def rings(p): return [p.exterior]+list(p.interiors)
def way(r):
    # a route around the world is kept in several parts, with a "ship" before those that begin across the water
    parts=json.load(open('work/parts.json')).get(r) if os.path.exists('work/parts.json') else None
    if not parts: return *way1(r),V[r],[]
    xy=[];M=[];ends=[];vias=[];ships=[];tot=0.0;n=0;full=0
    for name,ship in parts:
        a,m,e,k=way1(name); full+=k
        if vias and not ship: a,m=a[1:],m[1:]; e=e[1:]; vias=vias+V[name][1:]
        else: vias=vias+V[name]
        if ship: ships.append(n)
        xy.append(a); M.append(m+tot); ends+=[x+tot for x in e]; n+=len(a); tot=ends[-1]
    return np.vstack(xy),np.concatenate(M),ends,full,vias,ships
def way1(r):
    legs=[np.array(l) for l in json.load(open(f'work/route-{r}.json'))]; vias=V[r]
    # a side trip into a town that is no milestone is left out
    pts=[legs[0]]
    for i,l in enumerate(legs[1:],1):
        p=pts[-1]; k=0
        if not vias[i][1]:
            while k<min(len(p),len(l))-2 and np.allclose(p[-2-k],l[1+k],atol=1e-7): k+=1
        if k: pts[-1]=p[:len(p)-k]; l=l[k:]
        pts.append(l)
    out=[];M=[];ends=[0.0];tot=0.0
    lat0=np.mean([p[:,1].mean() for p in pts])
    for p in pts:
        d=np.r_[0,np.cumsum(geod.inv(p[:-1,0],p[:-1,1],p[1:,0],p[1:,1])[2])]+tot; tot=d[-1]; ends.append(tot)
        k=math.cos(math.radians(p[:,1].mean())); s=shapely.LineString(np.c_[p[:,0]*k,p[:,1]]).simplify(25/111200)
        sc=shapely.get_coordinates(s); idx=[];j=0
        full=np.c_[p[:,0]*k,p[:,1]]
        for c in sc:
            while not (full[j]==c).all(): j+=1
            idx.append(j); j+=1
        if out: idx=idx[1:]
        out.append(p[idx]); M.append(d[idx])
    return np.vstack(out),np.concatenate(M),ends,sum(len(p) for p in pts)
def base(b,r):
    F=lambda n:json.load(open(f'ne/{n}.geojson'))['features']; box=shapely.box(*b); tol=(b[2]-b[0])/7000; q=1000; min_a=(tol*10)**2
    G=lambda f:shapely.from_geojson(json.dumps(f['geometry'])) if f['geometry'] else shapely.Point()
    def P(names,flt=lambda p:True):
        o=[]
        for n in names:
            for f in F(n):
                if not flt(f['properties']): continue
                g=G(f)
                if not g.intersects(box): continue
                g=shapely.make_valid(g).intersection(box).simplify(tol)
                for p in polys(g):
                    if p.area>min_a: o+= [[enc(x.coords,q) for x in rings(p) if shapely.Polygon(x).area>min_a]]
        return o
    def L(names,flt=lambda p:True):
        o=[]
        for n in names:
            for f in F(n):
                if not flt(f['properties']): continue
                g=G(f)
                if g.intersects(box): o+=[enc(x.coords,q) for x in lines(g.intersection(box).simplify(tol)) if x.length>tol*8]
        return o
    big=b[2]-b[0]>25; us=r=='route-66'
    m={'land':P(['ne_10m_land','ne_10m_minor_islands']),'lakes':P(['ne_10m_lakes','ne_10m_lakes_europe'],lambda p:(p.get('scalerank') or 0)<=(6 if big else 12)),
       'rivers':L(['ne_10m_rivers_lake_centerlines','ne_10m_rivers_europe'],lambda p:(p.get('scalerank') or 0)<=(6 if big else 12)),
       'borders':L(['ne_10m_admin_0_boundary_lines_land'])}
    if us: m['borders']+=L(['ne_10m_admin_1_states_provinces_lines'],lambda p:p.get('adm0_a3')=='USA' or p.get('ADM0_A3')=='USA')
    m['countries']=[[f['properties']['NAME_EN'],round(f['properties']['LABEL_X'],2),round(f['properties']['LABEL_Y'],2)] for f in F('ne_10m_admin_0_countries') if box.contains(shapely.Point(f['properties']['LABEL_X'],f['properties']['LABEL_Y'])) and G(f).area>.3]
    return m
PL=pq.read_table('work/places.parquet').filter((pc.field('subtype')=='locality') & pc.field('class').isin(['city','town','village']))
PG=shapely.from_wkb(PL['geometry'].to_pylist()); PX,PY=shapely.get_x(PG),shapely.get_y(PG)
LATIN=lambda s:all(ord(c)<0x250 or 0x1e00<=ord(c)<0x2100 for c in s)
PLAIN=lambda s:''.join(c for c in unicodedata.normalize('NFD',s.replace('ł','l').replace('Ł','L')) if not unicodedata.combining(c)).lower()
def places(b,stops=()):
    i=np.flatnonzero((PX>b[0])&(PX<b[2])&(PY>b[1])&(PY<b[3])); t=PL.take(pa.array(i)); o=[]
    for j,n,c,p,s in zip(i,t['names'].to_pylist(),t['class'].to_pylist(),t['population'].to_pylist(),t['sources'].to_pylist()):
        if not osm(s): continue
        cm=dict(n['common'] or []); name=n['primary']; en=cm.get('en')
        if en and (not LATIN(name) or (p or 0)>=300000 and PLAIN(name)!=PLAIN(en)): name=en
        if not LATIN(name): name=cm.get('ja-Latn') or cm.get('ja_rm') or ''
        if name: o.append((float(PX[j]),float(PY[j]),name,{'city':0,'town':1,'village':2}[c],p or 0))
    return o
def main(r):
    t0=time.time(); xy,m,ends,nfull,vias,ships=way(r); name,about,facts=T[r]; keys=list(facts); d=f'{OUT}/{r}'
    os.makedirs(d,exist_ok=True); stops=[]
    mi=[i for i,v in enumerate(vias) if v[1]]
    for n,(i,key) in enumerate(zip(mi,keys)):
        stops.append({'name':key.split('#')[0],'at':round(ends[i]),'about':facts[key],'scene':S[r].split()[n]})
    L=ends[-1]; stops[-1]['at']=round(L)
    # past 180 degrees the numbers go on, so that the line does not jump back
    land=xy.copy(); xy[1:,0]+=np.cumsum(-360*np.round(np.diff(xy[:,0])/360))
    around=np.ptp(xy[:,0])>180
    # drawing for the list
    y=np.degrees(np.log(np.tan(np.pi/4+np.radians(xy[:,1])/2))); x=xy[:,0]; w=max(np.ptp(x),np.ptp(y))
    s=shapely.get_coordinates(shapely.LineString(np.c_[(x-x.min()+(w-np.ptp(x))/2)/w,1-(y-y.min()+(w-np.ptp(y))/2)/w]).simplify(0.006)).round(3)
    # the whole map: enough around the way for any shape of screen
    cx,cy=(x.min()+x.max())/2,(y.min()+y.max())/2; h=max(np.ptp(x),np.ptp(y))*1.15+.15
    unm=lambda v:math.degrees(2*math.atan(math.exp(math.radians(v)))-math.pi/2)
    hx=max(h,np.ptp(x)*.9,1.4*np.ptp(y)); hy=max(np.ptp(y)*.8,np.ptp(x)*1.65,h*.8)  # a phone held upright is more than twice as high as wide
    b=[cx-hx,unm(cy-hy),cx+hx,unm(cy+hy)]; B=None if around else base(b,r)
    big=[] if around else sorted(places(b),key=lambda p:-p[4]); near=[]
    for p in big:  # well-spread large towns
        if p[4]<(20000 if hx<4 else 100000) or len(near)>90: break
        if all(math.hypot((p[0]-n[0])*math.cos(math.radians(p[1])),p[1]-n[1])>hx/14 for n in near): near.append(p)
    # the detailed map along the way
    k=math.cos(math.radians(xy[:,1].mean()))
    parts=[]
    for piece in np.split(land,ships):
        c=np.asarray(shapely.LineString(piece).simplify(.002).coords)
        for a in range(0,len(c)-1,40):  # the scale changes from south to north
            q=c[a:a+41]; kk=math.cos(math.radians(q[:,1].mean())); g=shapely.LineString(np.c_[q[:,0]*kk,q[:,1]]).buffer(HALF/111200,quad_segs=8)
            parts.append(shapely.transform(g,lambda z,kk=kk:np.c_[z[:,0]/kk,z[:,1]]))
    rib=shapely.union_all(parts).simplify(.002); shapely.prepare(rib)
    x0,y0,x1,y1=rib.bounds; cells=[(i,j) for i in range(math.floor(x0/CELL[0]),math.ceil(x1/CELL[0])) for j in range(math.floor(y0/CELL[1]),math.ceil(y1/CELL[1])) if rib.intersects(shapely.box(i*CELL[0],j*CELL[1],(i+1)*CELL[0],(j+1)*CELL[1]))]
    # MAP_PART=2/8 makes the second eighth of the pieces, because all at once need much memory
    n_,of=map(int,os.environ.get('MAP_PART','1/1').split('/')); every=cells; cells=sorted(cells)[len(cells)*(n_-1)//of:len(cells)*n_//of]
    rib=rib.intersection(shapely.union_all([shapely.box(i*CELL[0]-1e-3,j*CELL[1]-1e-3,(i+1)*CELL[0]+1e-3,(j+1)*CELL[1]+1e-3) for i,j in cells])); shapely.prepare(rib); x0,y0,x1,y1=rib.bounds
    jobs=[(kd,o) for kd in KEEP for o in IDX[kd] if rib.intersects(shapely.box(o[2],o[4],o[3],o[5]))]
    with cf.ProcessPoolExecutor(2) as pool: got=list(pool.map(load,jobs,chunksize=4))
    D={}
    for kd in KEEP:
        t=[g for (q,_),g in zip(jobs,got) if q==kd and g.num_rows]
        if not t: D[kd]=None; continue
        t=pa.concat_tables(t); g=shapely.from_wkb(t['geometry'].to_pylist()); hit=shapely.intersects(rib,g); D[kd]=(t.filter(pa.array(hit)),g[hit])
    tree={kd:STRtree(v[1]) for kd,v in D.items() if v}
    def take(kd,cl,f=None):
        if not D[kd]: return []
        i=tree[kd].query(cl,predicate='intersects'); t=D[kd][0]; c=np.array(t['class'].to_pylist(),dtype=object)[i]; return [(D[kd][1][j],cc) for j,cc in zip(i,c) if f is None or f(cc)]
    size=0; tol=55/111200; Q=1e4; done=[]; allp=places([x0,y0,x1,y1])
    ar=lambda g,kk:g.area*kk*111.2**2
    for (i,j) in cells:
        kk=math.cos(math.radians((j+.5)*CELL[1])); cell=shapely.box(i*CELL[0]-4e-4,j*CELL[1]-4e-4,(i+1)*CELL[0]+4e-4,(j+1)*CELL[1]+4e-4); cl=cell.intersection(rib)
        if cl.is_empty: continue
        def area(gs,mn,grow=0,tl=tol):
            gs=[g for g in gs if g.geom_type.endswith('Polygon') and ar(g,kk)>(.01 if grow else mn/3)]
            if not gs: return []
            gs=shapely.simplify(np.array(gs,dtype=object),tol*.7 if grow else tol/4)
            g=shapely.union_all(shapely.make_valid(gs))
            if grow: g=shapely.make_valid(g.simplify(tol/2))
            if grow: g=g.buffer(grow,quad_segs=1,join_style='mitre',mitre_limit=1.5).buffer(-grow,quad_segs=1,join_style='mitre',mitre_limit=1.5)
            g=shapely.make_valid(g.simplify(tl)).intersection(cl)
            return [[enc(x.coords,Q) for x in rings(p) if ar(shapely.Polygon(x),kk)>mn] for p in polys(g) if ar(p,kk)>mn]
        def line_(gs,tl=tol,mn=600):
            gs=[g for g in gs if g.geom_type.endswith('LineString')]
            if not gs: return []
            g=shapely.line_merge(shapely.union_all(shapely.intersection(np.array(gs,dtype=object),cl)))
            return [enc(x.coords,Q) for x in lines(shapely.simplify(g,tl)) if x.length*111200>mn]
        wt=take('water',cl); rd=take('segment',cl)
        # both carriageways of a road become one line: later ones are dropped where an earlier one is close
        def roads(cs,cover):
            g=[a for a,cc in rd if cc in cs]
            if not g: return [],cover
            g=shapely.union_all(np.array(g,dtype=object)).intersection(cl)
            if cover is not None: g=g.difference(cover)
            keep=[];cov=cover
            for x in sorted(lines(shapely.line_merge(g)),key=lambda x:-x.length):
                if cov is not None: x=x.difference(cov)
                if x.is_empty: continue
                keep.append(x); bu=x.simplify(tol/2).buffer(45/111200,quad_segs=1); cov=bu if cov is None else cov.union(bu)
            return line_(keep,mn=300),cov
        main_,cov=roads(('motorway','trunk'),None); prim,cov=roads(('primary',),cov); sec,cov=roads(('secondary',),cov)
        ps=[p for p in allp if i*CELL[0]<=p[0]<(i+1)*CELL[0] and j*CELL[1]<=p[1]<(j+1)*CELL[1] and rib.contains(shapely.Point(p[0],p[1]))]
        o={'edge':[enc(x.coords,Q) for p in polys(cl) for x in rings(p)],
           'forest':area([g for g,_ in take('land',cl)]+[g for g,c in take('land_use',cl) if c=='forest'],.5,60/111200,tol*1.7),
           'town':area([g for g,c in take('land_use',cl) if c!='forest'],.3,90/111200,tol*1.6),
           'water':area([g for g,c in wt],.03,0,tol*.7),'rivers':line_([g for g,c in wt if c in('river','canal')],tol,2000),
           'main':main_,'primary':prim,'secondary':sec,
           'places':[[round(p[0],4),round(p[1],4),p[2],p[3],p[4]] for p in sorted(ps,key=lambda p:(p[3],-p[4]))]}
        s_=json.dumps(o,ensure_ascii=False,separators=(',',':')); open(f'{d}/{i}_{j}.json','w').write(s_); size+=len(s_.encode()); done.append(f'{i}_{j}')
    if of>1: done=[f'{i}_{j}' for i,j in every]
    W={'points':enc_way(xy,m),'cell':CELL,'cells':done,'box':[round(z,3) for z in b],'map':B,'cities':[[round(p[0],3),round(p[1],3),p[2]] for p in near]}
    if around: del W['map'],W['cities']; W['ships']=ships; W['box']=[round(z,3) for z in (x.min(),xy[:,1].min(),x.max(),xy[:,1].max())]
    s1=json.dumps(W,ensure_ascii=False,separators=(',',':')); open(f'{d}/way.json','w').write(s1)
    R={'id':r,'name':name,'about':about,'length':round(L),'shape':s.tolist(),'stops':stops}
    json.dump(R,open(f'{d}/route.json','w'),ensure_ascii=False,indent=1)
    print(r,f'{L/1000:.1f} km, {nfull} -> {len(xy)} points, way {len(s1)//1000} KB, {len(done)} pieces {size//1000} KB, base land {len(json.dumps(B))//1000} KB, {time.time()-t0:.0f}s',flush=True)
def enc_way(xy,m):
    # x, y in 1/100000 degree and metres from the start, each as the difference to the point before
    a=np.c_[np.round(xy*1e5),np.round(m)].astype(np.int64); return np.vstack([a[:1],np.diff(a,axis=0)]).ravel().tolist()
for r in sys.argv[2:]: main(r)
