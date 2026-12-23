# row group bbox index: file,rg,xmin,xmax,ymin,ymax
import pyarrow.parquet as pq, pyarrow.fs as fs, sys,json,concurrent.futures as cf
s3=fs.S3FileSystem(anonymous=True,region='us-west-2')
base='overturemaps-us-west-2/release/2026-12-16.0/'+sys.argv[1]
f=sorted(x.path for x in s3.get_file_info(fs.FileSelector(base)))
def go(p):
    m=pq.ParquetFile(s3.open_input_file(p)).metadata; r=[]
    names={m.schema.column(i).path:i for i in range(m.num_columns)}
    for g in range(m.num_row_groups):
        G=m.row_group(g); b=lambda c,k:getattr(G.column(names['bbox.'+c]).statistics,k)
        r.append((p,g,b('xmin','min'),b('xmax','max'),b('ymin','min'),b('ymax','max'),G.num_rows,G.total_byte_size))
    return r
with cf.ThreadPoolExecutor(16) as e: out=[y for r in e.map(go,f) for y in r]
json.dump(out,open(sys.argv[2],'w')); print(len(out))
w=lambda x,y:[o for o in out if o[2]<x<o[3] and o[4]<y<o[5]]
for q in [(21,52.2),(-9.1,38.7),(2.3,48.8)]: print(q,[(round(o[2],2),round(o[3],2),round(o[4],2),round(o[5],2)) for o in w(*q)][:6],len(w(*q)))
