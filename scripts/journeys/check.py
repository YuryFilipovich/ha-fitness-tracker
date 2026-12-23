from vias import R,vias
import duckdb,math,json
c=duckdb.connect()
t=c.execute("""select names.primary n, names.common cm, country, class, population, subtype, geometry from 'work/places.parquet' where country in ('PL','JP','DE','AT','IT','ES','FR','GB','US','PT','CZ','CH') and subtype in ('locality','localadmin','borough')""").to_arrow_table()
import shapely,numpy as np
g=t['geometry'].to_pylist()
G=shapely.from_wkb([bytes(x) if not isinstance(x,bytes) else x for x in g])
X=shapely.get_x(G);Y=shapely.get_y(G)
N=t['n'].to_pylist(); CM=t['cm'].to_pylist(); cl=t['class'].to_pylist(); po=t['population'].to_pylist(); st=t['subtype'].to_pylist()
out={}
for r in R:
    L=[]
    for names,m,la,lo in vias(r):
        d=np.hypot((X-lo)*math.cos(math.radians(la)),Y-la)*111.2
        near=np.flatnonzero(d<20)
        def en(i):
            q=CM[i]; q=dict(q) if q else {}
            return q
        hit=[i for i in near if any(k in ([N[i]]+list(en(i).values())) for k in names)]
        hit.sort(key=lambda i:((st[i]!='locality'),d[i]))
        if not hit:
            nn=sorted(near,key=lambda i:d[i])[:4]; print(r,names,'NOT FOUND',[(N[i],round(d[i],1)) for i in nn]); L.append((names[0],m,la,lo)); continue
        i=hit[0]
        if d[i]>2.0: print(r,names,'off by',round(d[i],1),'km',N[i],round(Y[i],3),round(X[i],3),cl[i])
        L.append((names[0],m,float(Y[i]),float(X[i])))
    out[r]=L
json.dump(out,open('work/vias.json','w'),ensure_ascii=False)
