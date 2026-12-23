# id: (from, to, [ (name, lat, lon), ... ])  '*' prefix: shown as a milestone
R = {
'krakow-zakopane': ('pl', '''*Kraków 50.061 19.937
*Wieliczka 49.987 20.065
*Myślenice 49.834 19.938
*Rabka-Zdrój 49.609 19.966
*Nowy Targ 49.477 20.032
Białka Tatrzańska 49.39 20.105
*Zakopane 49.299 19.949'''),
'warsaw-krakow': ('pl', '''*Warsaw 52.23 21.011
*Góra Kalwaria 51.98 21.215
*Warka 51.783 21.193
*Radom 51.402 21.147
*Szydłowiec 51.228 20.86
*Święta Katarzyna 50.90 20.88
*Kielce 50.87 20.628
*Chęciny 50.80 20.463
*Pińczów 50.52 20.526
*Miechów 50.356 20.028
*Ojców 50.21 19.83
*Kraków 50.061 19.937'''),
'zakopane-gdansk': ('pl', '''*Zakopane 49.299 19.949
*Nowy Targ 49.477 20.032
*Wadowice 49.883 19.493
*Kraków 50.061 19.937
*Olkusz 50.281 19.565
*Częstochowa 50.811 19.12
*Wieluń 51.22 18.57
*Sieradz 51.595 18.73
*Kalisz 51.762 18.091
*Gniezno 52.535 17.596
*Biskupin 52.79 17.73
*Toruń 53.01 18.604
*Chełmno 53.35 18.426
*Grudziądz 53.484 18.754
*Kwidzyn 53.735 18.931
*Malbork 54.036 19.027
*Gdańsk 54.352 18.647'''),
'tokyo-kyoto': ('jp', '''*Tokyo|Chūō 35.684 139.774
*Kawasaki 35.531 139.697
*Yokohama 35.447 139.642
*Fujisawa 35.339 139.49
*Odawara 35.256 139.16
*Hakone 35.232 139.107
*Mishima 35.119 138.919
*Fuji 35.161 138.676
*Shizuoka 34.976 138.383
*Kakegawa 34.769 137.998
*Hamamatsu 34.71 137.727
*Toyohashi 34.769 137.391
*Okazaki 34.955 137.174
*Nagoya 35.181 136.906
*Kuwana 35.062 136.684
*Kameyama 34.856 136.452
*Kusatsu 35.013 135.961
*Otsu|Ōtsu 35.018 135.855
*Kyoto 35.011 135.768'''),
'munich-venice': ('', '''*Munich 48.137 11.575
Wolfratshausen 47.913 11.42
*Bad Tölz 47.76 11.557
*Lenggries 47.68 11.573
Achenkirch 47.527 11.705
*Jenbach 47.392 11.772
*Hall in Tirol 47.283 11.507
Matrei am Brenner 47.128 11.453
*Sterzing|Sterzing - Vipiteno|Vipiteno 46.897 11.433
*Brixen|Bressanone 46.716 11.657
*Corvara in Badia|Corvara 46.55 11.873
*Alleghe 46.407 12.022
*Belluno 46.142 12.217
*Vittorio Veneto 45.98 12.30
*Conegliano 45.887 12.297
*Treviso 45.666 12.245
Mestre 45.494 12.242
*Venice 45.438 12.336'''),
'camino-frances': ('', '''*Saint-Jean-Pied-de-Port 43.163 -1.237
*Roncesvalles|Orreaga/Roncesvalles 43.009 -1.319
Burguete|Auritz/Burguete|Burguete/Auritz 42.99 -1.335
Zubiri 42.93 -1.504
Larrasoaña 42.901 -1.542
*Pamplona 42.817 -1.643
Zariquiegui 42.748 -1.722
Uterga 42.71 -1.76
*Puente la Reina 42.672 -1.814
Cirauqui 42.675 -1.891
*Estella|Estella-Lizarra 42.671 -2.032
Villamayor de Monjardín 42.629 -2.105
Los Arcos 42.57 -2.192
Viana 42.515 -2.371
*Logroño 42.466 -2.445
Navarrete 42.43 -2.561
Ventosa 42.404 -2.627
*Nájera 42.416 -2.733
Azofra 42.424 -2.801
Cirueña 42.413 -2.896
*Santo Domingo de la Calzada 42.441 -2.953
Grañón 42.45 -3.026
Belorado 42.42 -3.19
Villafranca Montes de Oca 42.389 -3.308
San Juan de Ortega 42.376 -3.437
Atapuerca 42.377 -3.507
*Burgos 42.341 -3.704
Tardajos 42.349 -3.817
Hornillos del Camino 42.339 -3.924
Hontanas 42.313 -4.045
*Castrojeriz 42.288 -4.139
Itero de la Vega 42.287 -4.258
Boadilla del Camino 42.258 -4.347
*Frómista 42.267 -4.406
Villalcázar de Sirga 42.317 -4.543
*Carrión de los Condes 42.338 -4.603
Calzadilla de la Cueza 42.332 -4.803
Terradillos de los Templarios|Terradillos de Templarios 42.363 -4.89
*Sahagún 42.371 -5.03
Bercianos del Real Camino 42.388 -5.145
El Burgo Ranero 42.423 -5.221
Mansilla de las Mulas 42.499 -5.417
*León 42.598 -5.567
Villadangos del Páramo 42.517 -5.766
Hospital de Órbigo 42.463 -5.883
*Astorga 42.458 -6.056
Santa Catalina de Somoza 42.455 -6.158
Rabanal del Camino 42.482 -6.285
Foncebadón 42.491 -6.343
El Acebo|El Acebo de San Miguel 42.499 -6.456
Molinaseca 42.538 -6.52
*Ponferrada 42.546 -6.596
Cacabelos 42.6 -6.724
*Villafranca del Bierzo 42.607 -6.808
Trabadelo 42.65 -6.88
Vega de Valcarce 42.665 -6.946
*O Cebreiro 42.708 -7.043
Triacastela 42.756 -7.24
*Sarria 42.777 -7.414
*Portomarín 42.807 -7.616
Ventas de Narón 42.835 -7.75
*Palas de Rei 42.873 -7.869
*Melide 42.914 -8.015
Arzúa 42.927 -8.164
O Pedrouzo 42.905 -8.362
Lavacolla 42.9 -8.446
*Santiago de Compostela 42.88 -8.545'''),
'lands-end-john-o-groats': ('gb', '''*Land's End 50.066 -5.714
*Penzance 50.119 -5.537
*Truro 50.263 -5.051
Bodmin 50.466 -4.72
*Launceston 50.637 -4.36
*Okehampton 50.739 -4.004
Tiverton 50.902 -3.491
*Taunton 51.015 -3.106
*Glastonbury 51.147 -2.714
*Bristol 51.454 -2.588
*Chepstow 51.642 -2.675
Monmouth 51.812 -2.716
*Hereford 52.056 -2.716
*Ludlow 52.368 -2.718
*Shrewsbury 52.708 -2.754
Whitchurch 52.969 -2.682
*Warrington 53.39 -2.597
Wigan 53.545 -2.632
*Preston 53.763 -2.703
*Lancaster 54.047 -2.801
*Kendal 54.328 -2.746
*Penrith 54.664 -2.752
*Carlisle 54.892 -2.933
*Gretna Green 54.996 -3.067
Moffat 55.334 -3.443
*Lanark 55.674 -3.782
*Falkirk 56.001 -3.784
*Stirling 56.117 -3.937
*Callander 56.244 -4.214
*Killin 56.468 -4.319
*Fort William 56.819 -5.105
*Fort Augustus 57.145 -4.681
*Inverness 57.478 -4.225
Tain 57.812 -4.055
*Dornoch 57.88 -4.029
Helmsdale 58.117 -3.653
*Wick 58.439 -3.093
*John o' Groats|John O'Groats 58.639 -3.07'''),
'paris-rome': ('', '''*Paris 48.853 2.349
*Fontainebleau 48.404 2.702
Sens 48.197 3.283
*Auxerre 47.798 3.573
*Vézelay 47.466 3.748
*Beaune 47.026 4.84
*Cluny 46.434 4.659
Mâcon 46.306 4.829
*Bourg-en-Bresse 46.205 5.225
*Annecy 45.899 6.129
Albertville 45.676 6.39
*Bourg-Saint-Maurice 45.618 6.769
*Aosta 45.737 7.32
*Ivrea 45.467 7.876
*Vercelli 45.32 8.418
*Pavia 45.185 9.158
*Piacenza 45.052 9.693
Fidenza 44.866 10.06
Berceto 44.51 9.99
*Pontremoli 44.376 9.88
*Lucca 43.843 10.505
*San Gimignano 43.468 11.043
*Siena 43.318 11.331
Radicofani 42.896 11.767
*Bolsena 42.645 11.986
*Viterbo 42.417 12.105
Sutri 42.247 12.216
*Rome 41.893 12.483'''),
'warsaw-lisbon': ('', '''*Warsaw 52.23 21.011
*Żelazowa Wola 52.255 20.317
*Łowicz 52.107 19.945
*Łódź 51.777 19.455
*Kalisz 51.762 18.091
*Wrocław 51.11 17.033
*Legnica 51.207 16.16
*Görlitz 51.153 14.987
*Dresden 51.051 13.738
*Freiberg 50.917 13.342
Chemnitz 50.833 12.92
*Bayreuth 49.945 11.577
*Nuremberg 49.453 11.077
*Rothenburg ob der Tauber 49.377 10.179
*Heidelberg 49.41 8.71
Karlsruhe 49.009 8.404
*Strasbourg 48.582 7.75
*Colmar 48.078 7.358
Belfort 47.638 6.863
*Besançon 47.238 6.024
*Beaune 47.026 4.84
*Cluny 46.434 4.659
*Clermont-Ferrand 45.777 3.082
*Brive-la-Gaillarde 45.159 1.533
*Sarlat-la-Canéda 44.889 1.216
*Bergerac 44.853 0.483
Mont-de-Marsan 43.89 -0.50
*Bayonne 43.493 -1.475
*San Sebastián|Donostia/San Sebastián|Donostia / San Sebastián|Donostia 43.321 -1.985
*Vitoria-Gasteiz 42.847 -2.673
*Burgos 42.341 -3.704
*Valladolid 41.652 -4.724
*Salamanca 40.965 -5.664
*Ciudad Rodrigo 40.6 -6.533
*Guarda 40.537 -7.268
*Coimbra 40.207 -8.429
*Tomar 39.603 -8.414
*Santarém 39.236 -8.686
*Lisbon 38.708 -9.137'''),
'route-66': ('us', '''*Chicago 41.879 -87.624
*Joliet 41.525 -88.082
*Pontiac 40.881 -88.63
Bloomington 40.484 -88.994
*Springfield 39.799 -89.644
Litchfield 39.175 -89.654
*St. Louis 38.627 -90.199
*Cuba 38.063 -91.403
Rolla 37.951 -91.771
Lebanon 37.68 -92.664
*Springfield 37.209 -93.292
*Joplin 37.084 -94.513
*Miami 36.875 -94.877
*Tulsa 36.154 -95.993
*Oklahoma City 35.468 -97.516
*Clinton 35.515 -98.967
*Shamrock 35.214 -100.249
*Amarillo 35.199 -101.845
*Adrian 35.274 -102.665
*Tucumcari 35.172 -103.725
Santa Rosa 34.939 -104.683
*Santa Fe 35.687 -105.938
*Albuquerque 35.084 -106.651
*Gallup 35.528 -108.743
*Holbrook 34.902 -110.158
*Winslow 35.024 -110.697
*Flagstaff 35.198 -111.651
*Williams 35.25 -112.191
*Seligman 35.326 -112.877
*Kingman 35.189 -114.053
*Oatman 35.026 -114.383
*Needles 34.848 -114.614
*Amboy 34.558 -115.745
*Barstow 34.896 -117.023
Victorville 34.536 -117.291
*Pasadena 34.146 -118.144
*Santa Monica 34.01 -118.496'''),
}
def vias(rid):
    out=[]
    for l in R[rid][1].splitlines():
        *n,la,lo=l.split(); n=' '.join(n); m=n.startswith('*'); n=n.lstrip('*').split('|')
        out.append((n,m,float(la),float(lo)))
    return out
