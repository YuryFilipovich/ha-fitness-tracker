# Adds the way around the world to work/vias.json, in parts that can be routed at the same time, and prints
# their names for route.py. '*': shown as a milestone. '~': reached by ship, so nobody walks there.
import json
W='''*Lisbon 38.71 -9.14
Santarém 39.236 -8.685
*Badajoz 38.878 -6.970
Trujillo 39.46 -5.88
*Toledo 39.857 -4.024
*Madrid 40.417 -3.703
Guadalajara 40.633 -3.16
Calatayud 41.353 -1.643
*Zaragoza 41.65 -0.88
Lleida 41.614 0.626
*Barcelona 41.385 2.17
Girona 41.98 2.82
*Perpignan 42.698 2.895
Narbonne 43.184 3.003
Montpellier 43.61 3.877
*Arles 43.677 4.63
Aix-en-Provence 43.529 5.447
Draguignan 43.54 6.465
*Nice 43.70 7.266
Imperia 43.889 8.04
*Genoa 44.407 8.934
Piacenza 45.052 9.693
*Verona 45.438 10.992
Mestre 45.49 12.24
*Venice 45.438 12.32
Mestre 45.49 12.24
*Trieste 45.65 13.77
*Ljubljana 46.05 14.506
*Zagreb 45.815 15.98
Slavonski Brod 45.16 18.016
*Belgrade 44.817 20.457
*Niš 43.32 21.896
*Sofia 42.697 23.322
*Plovdiv 42.15 24.75
*Edirne 41.677 26.556
Lüleburgaz 41.40 27.36
*Istanbul 41.0165 28.9735
~Kadıköy 40.9917 29.0245
Izmit 40.765 29.94
Bolu 40.735 31.61
*Ankara 39.93 32.86
Yozgat 39.82 34.81
*Sivas 39.748 37.016
Erzincan 39.75 39.49
*Erzurum 39.905 41.265
Artvin 41.18 41.82
*Batumi 41.65 41.64
*Kutaisi 42.267 42.70
*Tbilisi 41.716 44.783
*Ganja 40.683 46.36
Yevlakh 40.617 47.15
Kürdəmir 40.345 48.15
Hacıqabul 40.04 48.93
*Baku 40.376 49.833
~*Aktau 43.65 51.17
Shetpe 44.142 52.15
*Beyneu 45.317 55.2
Jasliq 43.96 57.49
Qoʻngʻirot 43.04 58.84
*Nukus 42.46 59.61
Toʻrtkoʻl 41.55 61.0
Gazli 40.133 63.45
*Bukhara 39.775 64.42
*Samarkand 39.655 66.96
Jizzax 40.12 67.84
*Tashkent 41.31 69.28
*Shymkent 42.32 69.59
*Taraz 42.9 71.37
Merke 42.87 73.18
*Almaty 43.24 76.91
Shonzhy 43.54 79.47
Zharkent 44.17 80.0
Khorgas 44.21 80.41
*Yining 43.91 81.32
Jinghe 44.6 82.89
Karamay 45.59 84.87
Shihezi 44.30 86.04
Changji 44.012 87.264
*Ürümqi 43.825 87.617
Dabancheng 43.36 88.31
*Turpan 42.95 89.18
Shanshan 42.87 90.17
*Hami 42.83 93.51
Liuyuan 41.03 95.45
*Dunhuang 40.14 94.66
Guazhou 40.52 95.78
*Jiayuguan 39.77 98.29
Zhangye 38.93 100.45
Wuwei 37.93 102.64
*Lanzhou 36.06 103.83
Dingxi 35.58 104.62
Tianshui 34.58 105.72
Baoji 34.36 107.24
*Xi'an 34.26 108.94
*Luoyang 34.62 112.45
Zhengzhou 34.75 113.63
*Kaifeng 34.80 114.31
Xuzhou 34.267 117.181
Bengbu 32.92 117.39
*Nanjing 32.06 118.80
*Suzhou 31.30 120.58
*Shanghai 31.23 121.47
~*San Francisco 37.79 -122.40
San Rafael 37.973 -122.53
Vallejo 38.104 -122.256
*Sacramento 38.58 -121.49
South Lake Tahoe 38.94 -119.98
*Carson City 39.16 -119.77
Fallon 39.47 -118.78
*Austin 39.49 -117.07
Ely 39.25 -114.89
Delta 39.35 -112.58
*Provo 40.23 -111.66
Price 39.60 -110.81
*Grand Junction 39.06 -108.55
Glenwood Springs 39.55 -107.32
Leadville 39.25 -106.29
*Denver 39.74 -104.99
Sterling 40.63 -103.21
*North Platte 41.12 -100.77
Kearney 40.70 -99.08
Lincoln 40.81 -96.70
*Omaha 41.26 -95.94
*Des Moines 41.59 -93.62
Davenport 41.52 -90.58
*Chicago 41.88 -87.63
South Bend 41.68 -86.25
Toledo 41.65 -83.54
*Cleveland 41.50 -81.69
*Pittsburgh 40.44 -80.0
Altoona 40.52 -78.39
Harrisburg 40.27 -76.88
*Philadelphia 39.95 -75.165
Trenton 40.22 -74.76
Newark 40.735 -74.17
Fort Lee 40.851 -73.97
*New York 40.713 -74.006
~*Cascais 38.697 -9.421
*Lisbon 38.71 -9.14'''
V=json.load(open('work/vias.json')); P=json.load(open('work/parts.json')) if __import__('os').path.exists('work/parts.json') else {}
parts=[]
for l in W.splitlines():
    ship=l[0]=='~'; l=l.lstrip('~'); mile=l[0]=='*'; name,lat,lon=l.lstrip('*').rsplit(' ',2); via=[name,mile,float(lat),float(lon)]
    if not parts or ship: parts.append((ship,[via]))
    elif len(parts[-1][1])>25: parts.append((False,[parts[-1][1][-1],via]))
    else: parts[-1][1].append(via)
P['around-the-world']=[[f'around-{i}',ship] for i,(ship,_) in enumerate(parts)]
for i,(_,v) in enumerate(parts): V[f'around-{i}']=v
json.dump(V,open('work/vias.json','w'),ensure_ascii=False); json.dump(P,open('work/parts.json','w'))
print(*(n for n,_ in P['around-the-world']))
