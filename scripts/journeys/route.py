# walks each leg on OpenStreetMap roads (Overture release) and writes work/route-<id>.json
import json,os,numpy as np,pyarrow as pa,pyarrow.parquet as pq,pyarrow.compute as pc,pyarrow.fs as fs,shapely,concurrent.futures as cf,time
from shapely.ops import substring
from scipy.sparse import csr_matrix
from scipy.sparse.csgraph import dijkstra,connected_components
from pyproj import Geod
geod=Geod(ellps='WGS84')
s3=fs.S3FileSystem(anonymous=True,region='us-west-2')
IDX=json.load(open('work/seg.json'))
COST={'primary':1.7,'secondary':1.3,'tertiary':1.08,'unclassified':1.0,'residential':1.05,'living_street':1.0,'pedestrian':1.0,'track':1.1,'path':1.15,'cycleway':1.0,'footway':1.15,'bridleway':1.2,'trunk':4.0,'service':1.5,'steps':2.0}
CN=list(COST); CW=np.array([COST[k] for k in CN])
SEG=pa.schema([('a',pa.string()),('b',pa.string()),('len',pa.float32()),('cls',pa.int8()),('bad',pa.bool_()),('fa',pa.float32()),('fb',pa.float32()),('sid',pa.string()),('g',pa.binary())])
def load(o):
    p,g=o[0],o[1]; fn='cache/%s-%d.parquet'%(p.split('part-')[1][:5],g)
    if os.path.exists(fn):
        try: return pq.read_table(fn)
        except Exception: os.remove(fn)
    for k in range(4):
        try:
            t=pq.ParquetFile(s3.open_input_file(p),pre_buffer=True).read_row_group(g,columns=['id','geometry','subtype','class','connectors','access_restrictions','sources']); break
        except Exception as e:
            if k==3: raise
            time.sleep(2)
    t=t.filter(pc.and_(pc.equal(t['subtype'],'road'),pc.is_in(t['class'],pa.array(CN))))
    # sidewalks and crossings are left out: they double every street
    A={k:[] for k in SEG.names}
    ids=t['id'].to_pylist(); geo=t['geometry'].to_pylist(); cl=t['class'].to_pylist(); con=t['connectors'].to_pylist(); acc=t['access_restrictions'].to_pylist(); src=t['sources'].to_pylist()
    G=shapely.from_wkb(geo)
    for i in range(len(ids)):
        if any(s['dataset']!='OpenStreetMap' for s in src[i] or [] if not s.get('property')): continue
        bad=False
        for a in acc[i] or []:
            w=a['when'] or {}
            if a['access_type']=='denied' and not w.get('heading') and not w.get('during') and not w.get('vehicle') and not w.get('using') and not w.get('recognized'):
                m=w.get('mode')
                if not m or 'foot' in m: bad=True
        xy=shapely.get_coordinates(G[i]); 
        L=abs(geod.line_length(xy[:,0],xy[:,1]))
        cs=sorted(con[i],key=lambda c:c['at'])
        for u,v in zip(cs,cs[1:]):
            if v['at']<=u['at']: continue
            A['a'].append(u['connector_id']);A['b'].append(v['connector_id']);A['len'].append(L*(v['at']-u['at']));A['cls'].append(CN.index(cl[i]));A['bad'].append(bad);A['fa'].append(u['at']);A['fb'].append(v['at']);A['sid'].append(ids[i]);A['g'].append(geo[i])
    t=pa.table(A,schema=SEG); pq.write_table(t,fn+'.%d'%os.getpid(),compression='zstd'); os.replace(fn+'.%d'%os.getpid(),fn); return t
def cut(wkb,fa,fb):
    g=shapely.from_wkb(wkb); xy=shapely.get_coordinates(g)
    if fa<=1e-7 and fb>=1-1e-7: return xy
    d=np.r_[0,np.cumsum(geod.inv(xy[:-1,0],xy[:-1,1],xy[1:,0],xy[1:,1])[2])]
    a,b=fa*d[-1],fb*d[-1]; k=(d>a+.01)&(d<b-.01)
    p=lambda s:(np.interp(s,d,xy[:,0]),np.interp(s,d,xy[:,1]))
    return np.vstack([[p(a)],xy[k],[p(b)]])
def leg(A,B,pool):
    (_,_,la,lo),(_,_,lb,mb)=A,B
    k=np.cos(np.radians((la+lb)/2)); d=np.hypot((lo-mb)*k,la-lb)*111.2
    mar=max(8,0.22*d)
    for f in (1,2,4):
        m=mar*f/111.2; x0,x1,y0,y1=min(lo,mb)-m/k,max(lo,mb)+m/k,min(la,lb)-m,max(la,lb)+m
        # only what lies near the straight line
        ab=shapely.LineString([(lo*k,la),(mb*k,lb)]).buffer(m)
        gs=[o for o in IDX if o[2]<x1 and o[3]>x0 and o[4]<y1 and o[5]>y0 and ab.intersects(shapely.box(o[2]*k,o[4],o[3]*k,o[5]))]
        t=pa.concat_tables(list(pool.map(load,gs)))
        node=pa.chunked_array([*t['a'].chunks,*t['b'].chunks]).combine_chunks().dictionary_encode()
        code=node.indices.to_numpy(); n=len(node.dictionary); u,v=code[:t.num_rows],code[t.num_rows:]
        w=t['len'].to_numpy()*CW[t['cls'].to_numpy()]*np.where(t['bad'].to_numpy(),8,1)+0.5
        # ends of the leg: the closest junction of ordinary streets
        cls=t['cls'].to_numpy(); st=np.isin(cls,[CN.index(c) for c in ('residential','tertiary','secondary','unclassified','living_street','pedestrian','primary')])
        o=np.lexsort((w,v,u)); uu,vv,ww=u[o],v[o],w[o]
        lo_,hi_=np.minimum(uu,vv),np.maximum(uu,vv); o2=np.lexsort((ww,hi_,lo_)); lo_,hi_,ww=lo_[o2],hi_[o2],ww[o2]; first=np.r_[True,(lo_[1:]!=lo_[:-1])|(hi_[1:]!=hi_[:-1])]; idx=o[o2][first]
        M=csr_matrix((w[idx],(u[idx],v[idx])),shape=(n,n))
        comp=connected_components(M,directed=False)[1]; big=[None]
        def snap(lat,lon,fixed=None):
            if fixed is not None:
                h=pc.index(node.dictionary,fixed).as_py(); 
                if h>=0: big[0]=comp[h]; return h
            if big[0] is None:  # the road network around the first town
                a=np.flatnonzero(st); gg=shapely.get_point(shapely.from_wkb(t['g'].take(pa.array(a)).to_pylist()),0)
                near=a[np.hypot((shapely.get_x(gg)-lon)*k,shapely.get_y(gg)-lat)<5/111.2]; big[0]=np.bincount(comp[u[near]]).argmax()
            cand=np.flatnonzero(st&(comp[u]==big[0]))
            gg=shapely.get_point(shapely.from_wkb(t['g'].take(pa.array(cand)).to_pylist()),0)
            dd=np.hypot((shapely.get_x(gg)-lon)*k,shapely.get_y(gg)-lat); far[0]=max(far[0],dd.min()*111.2); return u[cand[dd.argmin()]]
        far=[0]; s=snap(la,lo,A_fixed[0]); e=snap(lb,mb)
        D,P=dijkstra(M,directed=False,indices=s,return_predecessors=True)
        if np.isfinite(D[e]) and far[0]<5: break  # else the road between them leaves this piece of the map
        print('  widening',A[0],B[0],flush=True)
    else: raise SystemExit('no way %s %s'%(A[0],B[0]))
    path=[e]
    while path[-1]!=s: path.append(P[path[-1]])
    path=path[::-1]
    pair={}
    key=lo_[first].astype(np.int64)*n+hi_[first]
    pts=[];stat={}
    for a,b in zip(path,path[1:]):
        q=min(a,b)*np.int64(n)+max(a,b); i=idx[np.searchsorted(key,q)]
        xy=cut(t['g'][int(i)].as_py(),t['fa'][int(i)].as_py(),t['fb'][int(i)].as_py())
        if u[i]!=a: xy=xy[::-1]
        pts.append(xy if not pts else xy[1:]); c=CN[cls[i]]; stat[c]=stat.get(c,0)+float(t['len'][int(i)].as_py())
        if t['bad'][int(i)].as_py(): stat['closed']=stat.get('closed',0)+float(t['len'][int(i)].as_py())
    A_fixed[0]=node.dictionary[int(e)].as_py()
    return np.vstack(pts),stat,d
A_fixed=[None]
V=json.load(open('work/vias.json'))
if __name__=='__main__':
    with cf.ProcessPoolExecutor(4) as pool:
        for r in sys.argv[1:]:
            t0=time.time(); A_fixed[0]=None; legs=[];tot={}
            for A,B in zip(V[r],V[r][1:]):
                xy,st,d=leg(A,B,pool); L=geod.line_length(xy[:,0],xy[:,1])/1000
                for c in st: tot[c]=tot.get(c,0)+st[c]/1000
                legs.append(xy.tolist()); flag=' <<<' if L>1.45*d+2 else ''
                print(f'  {A[0]} > {B[0]}: {L:.1f} km, straight {d:.1f}{flag}',flush=True)
            json.dump(legs,open(f'work/route-{r}.json','w'))
            print(r,'TOTAL',round(sum(geod.line_length(*np.array(l).T) for l in legs)/1000,1),{k:round(v) for k,v in sorted(tot.items(),key=lambda x:-x[1])},f'{time.time()-t0:.0f}s',flush=True)
