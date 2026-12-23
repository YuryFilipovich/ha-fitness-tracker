# all localities of the world with names, kept small
import pyarrow.parquet as pq, pyarrow.fs as fs, pyarrow.compute as pc, pyarrow as pa
s3=fs.S3FileSystem(anonymous=True,region='us-west-2')
b='overturemaps-us-west-2/release/2026-12-16.0/theme=divisions/type=division'
f=[x.path for x in s3.get_file_info(fs.FileSelector(b))][0]
F=pq.ParquetFile(s3.open_input_file(f)); print(F.schema_arrow.names)
t=F.read(columns=['id','geometry','country','names','subtype','class','population','sources'])
t=t.filter(pc.field('subtype').isin(['locality','localadmin','borough','macrohood','neighborhood'])); print(t.num_rows)
pq.write_table(t,'work/places.parquet')
