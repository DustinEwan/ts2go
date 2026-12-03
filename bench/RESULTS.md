# Benchmark results

- Generated: 2026-12-03T17:51:10Z
- Node: v24.22.2 (pinned v24.22.2)
- Go: go1.26.8
- jiti: 2.7.0 (vendored from microPi)
- Scaled iterations: 500
- Cache behavior: cold Node uses a fresh jiti cache directory per sample; warm Node reuses a shared directory. `Cache files` is the number of files left in that directory.

## Parity

| Case | OK | Lines |
| --- | --- | --- |
| apis | true | 6 |
| hot/apis | true | 6 |
| array_methods | true | 14 |
| hot/array_methods | true | 14 |
| async | true | 34 |
| hot/async | true | 34 |
| for_of | true | 11 |
| hot/for_of | true | 11 |
| generics | true | 3 |
| hot/generics | true | 3 |
| microtasks | true | 4 |
| hot/microtasks | true | 4 |
| modules | true | 1 |
| hot/modules | true | 1 |
| ops | true | 10 |
| hot/ops | true | 10 |
| promises | true | 4 |
| hot/promises | true | 4 |
| string_methods | true | 12 |
| hot/string_methods | true | 12 |
| switch | true | 4 |
| hot/switch | true | 4 |
| throws | true | 1 |
| hot/throws | true | 1 |
| try_catch | true | 24 |
| hot/try_catch | true | 24 |
| type_erasure | true | 5 |
| hot/type_erasure | true | 5 |
| utilities | true | 8 |
| hot/utilities | true | 8 |
| scaled-fib-1 | true | 1 |
| hot/scaled-fib-1 | true | 1 |
| scaled-fib-500 | true | 1 |
| hot/scaled-fib-500 | true | 1 |
| scaled-array-1 | true | 1 |
| hot/scaled-array-1 | true | 1 |
| scaled-array-500 | true | 1 |
| hot/scaled-array-500 | true | 1 |
| scaled-string-1 | true | 1 |
| hot/scaled-string-1 | true | 1 |
| scaled-string-500 | true | 1 |
| hot/scaled-string-500 | true | 1 |
| scaled-json-1 | true | 1 |
| hot/scaled-json-1 | true | 1 |
| scaled-json-500 | true | 1 |
| hot/scaled-json-500 | true | 1 |
| scaled-promises-1 | true | 1 |
| hot/scaled-promises-1 | true | 1 |
| scaled-promises-500 | true | 1 |
| hot/scaled-promises-500 | true | 1 |

## Measurements

| Case | Engine | Mode | Median ns/op | p10 | p90 | Script ns | Steady ns/iter | Cache files |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| apis | node | cold | 195762681 | 195762681 | 195762681 | 128193000 | 0 | 1 |
| apis | node | cold | 196494085 | 189312256 | 204973534 | 129286000 | 0 | 1 |
| array_methods | node | cold | 199715433 | 199715433 | 199715433 | 135729000 | 0 | 1 |
| array_methods | node | cold | 204225583 | 200049251 | 214501069 | 137934833 | 0 | 1 |
| async | node | cold | 223382130 | 223382130 | 223382130 | 158031000 | 0 | 1 |
| async | node | cold | 221461492 | 220422324 | 237609426 | 157516000 | 0 | 1 |
| async | node | cold | 221911527 | 220578380 | 248418610 | 159706800 | 0 | 1 |
| for_of | node | cold | 224795189 | 224795189 | 224795189 | 146161000 | 0 | 1 |
| for_of | node | cold | 194821940 | 190180439 | 203090829 | 129845500 | 0 | 1 |
| for_of | node | cold | 195810828 | 190592300 | 201309430 | 129982667 | 0 | 1 |
| generics | node | cold | 192831439 | 192831439 | 192831439 | 127805000 | 0 | 1 |
| generics | node | cold | 195371779 | 190167816 | 199707754 | 129939333 | 0 | 1 |
| microtasks | node | cold | 173625568 | 173625568 | 173625568 | 112683000 | 0 | 1 |
| microtasks | node | cold | 184300487 | 183128712 | 192761406 | 121198000 | 0 | 1 |
| modules | node | cold | 200839203 | 200839203 | 200839203 | 134572000 | 0 | 2 |
| modules | node | cold | 203138299 | 203087012 | 208369764 | 139390750 | 0 | 2 |
| modules | node | cold | 200713720 | 199704713 | 206736033 | 138364200 | 0 | 2 |
| ops | node | cold | 203195022 | 203195022 | 203195022 | 135307000 | 0 | 1 |
| ops | node | cold | 193711456 | 192218842 | 201617425 | 129295250 | 0 | 1 |
| ops | node | cold | 190222906 | 187382782 | 196137753 | 125862500 | 0 | 1 |
| promises | node | cold | 196744116 | 196744116 | 196744116 | 126638000 | 0 | 1 |
| promises | node | cold | 188981522 | 187695942 | 200618153 | 124592000 | 0 | 1 |
| string_methods | node | cold | 200086037 | 200086037 | 200086037 | 134742000 | 0 | 1 |
| string_methods | node | cold | 198434706 | 191487217 | 202715782 | 131237500 | 0 | 1 |
| string_methods | node | cold | 198782622 | 197346730 | 203022340 | 131697167 | 0 | 1 |
| switch | node | cold | 182076199 | 182076199 | 182076199 | 118512000 | 0 | 1 |
| switch | node | cold | 191344100 | 185498428 | 246103799 | 132852000 | 0 | 1 |
| throws | node | cold | 195354482 | 195354482 | 195354482 | 114844000 | 0 | 1 |
| throws | node | cold | 185404494 | 176867582 | 194065608 | 114499500 | 0 | 1 |
| try_catch | node | cold | 204136225 | 204136225 | 204136225 | 137271000 | 0 | 1 |
| try_catch | node | cold | 197863071 | 197811116 | 214576928 | 138472750 | 0 | 1 |
| try_catch | node | cold | 201577109 | 200562844 | 205673480 | 135438800 | 0 | 1 |
| type_erasure | node | cold | 205801983 | 205801983 | 205801983 | 131783000 | 0 | 1 |
| type_erasure | node | cold | 197710405 | 192174521 | 197955612 | 128759500 | 0 | 1 |
| type_erasure | node | cold | 197215614 | 195192501 | 211560441 | 133387833 | 0 | 1 |
| utilities | node | cold | 218111002 | 218111002 | 218111002 | 151606000 | 0 | 1 |
| utilities | node | cold | 211607350 | 210936306 | 224535003 | 147530250 | 0 | 1 |
| utilities | node | cold | 221605970 | 212761047 | 261481027 | 156735400 | 0 | 1 |
| scaled-fib-1 | node | cold | 203633161 | 203633161 | 203633161 | 135700000 | 0 | 1 |
| scaled-fib-1 | node | cold | 203912446 | 200521461 | 219969055 | 140158500 | 0 | 1 |
| scaled-fib-1 | node | cold | 203388206 | 196648652 | 205359400 | 133784000 | 0 | 1 |
| scaled-fib-500 | node | cold | 220699432 | 220699432 | 220699432 | 152845000 | 0 | 1 |
| scaled-fib-500 | node | cold | 225399519 | 224638487 | 239302127 | 161607000 | 0 | 1 |
| scaled-fib-500 | node | cold | 225849283 | 221512773 | 230057465 | 157469200 | 0 | 1 |
| scaled-array-1 | node | cold | 200235582 | 200235582 | 200235582 | 136632000 | 0 | 1 |
| scaled-array-1 | node | cold | 203987104 | 201181621 | 209541261 | 138633250 | 0 | 1 |
| scaled-array-1 | node | cold | 209510552 | 193889357 | 214596427 | 139073800 | 0 | 1 |
| scaled-array-500 | node | cold | 205054735 | 205054735 | 205054735 | 139880000 | 0 | 1 |
| scaled-array-500 | node | cold | 200623817 | 196823078 | 221497107 | 139385500 | 0 | 1 |
| scaled-array-500 | node | cold | 209949451 | 200271246 | 223126968 | 140289200 | 0 | 1 |
| scaled-string-1 | node | cold | 198936693 | 198936693 | 198936693 | 133358000 | 0 | 1 |
| scaled-string-1 | node | cold | 199425019 | 196430187 | 262364487 | 140325000 | 0 | 1 |
| scaled-string-500 | node | cold | 210681973 | 210681973 | 210681973 | 131682000 | 0 | 1 |
| scaled-string-500 | node | cold | 193893791 | 192315203 | 213031745 | 133543750 | 0 | 1 |
| scaled-string-500 | node | cold | 195419673 | 192609727 | 221535850 | 133400833 | 0 | 1 |
| scaled-json-1 | node | cold | 200178873 | 200178873 | 200178873 | 134827000 | 0 | 1 |
| scaled-json-1 | node | cold | 200552226 | 197722448 | 207097178 | 134618500 | 0 | 1 |
| scaled-json-1 | node | cold | 201303985 | 197874476 | 208584827 | 133450200 | 0 | 1 |
| scaled-json-500 | node | cold | 202005266 | 202005266 | 202005266 | 134136000 | 0 | 1 |
| scaled-json-500 | node | cold | 206303530 | 201500181 | 210826373 | 137256250 | 0 | 1 |
| scaled-json-500 | node | cold | 201036536 | 199432921 | 211315588 | 136190200 | 0 | 1 |
| scaled-promises-1 | node | cold | 206867365 | 206867365 | 206867365 | 141203000 | 0 | 1 |
| scaled-promises-1 | node | cold | 208867764 | 204853751 | 210343260 | 141332000 | 0 | 1 |
| scaled-promises-1 | node | cold | 219099134 | 211873978 | 232654527 | 148013800 | 0 | 1 |
| scaled-promises-500 | node | cold | 199481268 | 199481268 | 199481268 | 132570000 | 0 | 1 |
| scaled-promises-500 | node | cold | 205088541 | 198844649 | 212309044 | 139858333 | 0 | 1 |
| apis | go | cold | 2142033 | 2142033 | 2142033 | 0 | 0 | 0 |
| apis | go | cold | 1762006 | 1614346 | 1985726 | 0 | 0 | 0 |
| apis | go | cold | 1827170 | 1690806 | 2149807 | 0 | 0 | 0 |
| array_methods | go | cold | 2473352 | 2473352 | 2473352 | 0 | 0 | 0 |
| array_methods | go | cold | 1925486 | 1758429 | 2192393 | 0 | 0 | 0 |
| array_methods | go | cold | 1899677 | 1756104 | 2164800 | 0 | 0 | 0 |
| async | go | cold | 2759815 | 2759815 | 2759815 | 0 | 0 | 0 |
| async | go | cold | 2244712 | 2119409 | 2636010 | 0 | 0 | 0 |
| async | go | cold | 2159501 | 2031728 | 2358975 | 0 | 0 | 0 |
| for_of | go | cold | 2238480 | 2238480 | 2238480 | 0 | 0 | 0 |
| for_of | go | cold | 1916318 | 1748225 | 2189803 | 0 | 0 | 0 |
| for_of | go | cold | 1825005 | 1682164 | 2078137 | 0 | 0 | 0 |
| generics | go | cold | 2392188 | 2392188 | 2392188 | 0 | 0 | 0 |
| generics | go | cold | 1809090 | 1683612 | 2000915 | 0 | 0 | 0 |
| generics | go | cold | 1720799 | 1611921 | 1903379 | 0 | 0 | 0 |
| microtasks | go | cold | 1964466 | 1964466 | 1964466 | 0 | 0 | 0 |
| microtasks | go | cold | 1676223 | 1584354 | 1852277 | 0 | 0 | 0 |
| microtasks | go | cold | 1703881 | 1584520 | 1894403 | 0 | 0 | 0 |
| modules | go | cold | 1986066 | 1986066 | 1986066 | 0 | 0 | 0 |
| modules | go | cold | 1668784 | 1552904 | 1874695 | 0 | 0 | 0 |
| modules | go | cold | 1694017 | 1566931 | 1915990 | 0 | 0 | 0 |
| ops | go | cold | 1841237 | 1841237 | 1841237 | 0 | 0 | 0 |
| ops | go | cold | 1782761 | 1651827 | 2089144 | 0 | 0 | 0 |
| ops | go | cold | 1843842 | 1673589 | 2299102 | 0 | 0 | 0 |
| promises | go | cold | 2512723 | 2512723 | 2512723 | 0 | 0 | 0 |
| promises | go | cold | 1699899 | 1602023 | 1863070 | 0 | 0 | 0 |
| promises | go | cold | 1691242 | 1581619 | 1858946 | 0 | 0 | 0 |
| string_methods | go | cold | 2227722 | 2227722 | 2227722 | 0 | 0 | 0 |
| string_methods | go | cold | 1867804 | 1743356 | 2082560 | 0 | 0 | 0 |
| string_methods | go | cold | 1877756 | 1733832 | 2124189 | 0 | 0 | 0 |
| switch | go | cold | 1833131 | 1833131 | 1833131 | 0 | 0 | 0 |
| switch | go | cold | 1745034 | 1629975 | 1914551 | 0 | 0 | 0 |
| switch | go | cold | 1665333 | 1556255 | 1859046 | 0 | 0 | 0 |
| throws | go | cold | 1748982 | 1748982 | 1748982 | 0 | 0 | 0 |
| throws | go | cold | 1686702 | 1580362 | 1873497 | 0 | 0 | 0 |
| throws | go | cold | 1701492 | 1584213 | 1902864 | 0 | 0 | 0 |
| try_catch | go | cold | 2476332 | 2476332 | 2476332 | 0 | 0 | 0 |
| try_catch | go | cold | 1903565 | 1733918 | 2159727 | 0 | 0 | 0 |
| try_catch | go | cold | 1871305 | 1728318 | 2147830 | 0 | 0 | 0 |
| type_erasure | go | cold | 1838843 | 1838843 | 1838843 | 0 | 0 | 0 |
| type_erasure | go | cold | 1796046 | 1666750 | 2021244 | 0 | 0 | 0 |
| type_erasure | go | cold | 1835431 | 1678553 | 2212337 | 0 | 0 | 0 |
| utilities | go | cold | 2199853 | 2199853 | 2199853 | 0 | 0 | 0 |
| utilities | go | cold | 1903460 | 1729680 | 2155213 | 0 | 0 | 0 |
| utilities | go | cold | 1916010 | 1754753 | 2259562 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3978807 | 3978807 | 3978807 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3762636 | 3522360 | 4160152 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3671442 | 3495664 | 4006079 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 1284927293 | 1284927293 | 1284927293 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 2212742 | 2212742 | 2212742 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1825547 | 1673979 | 2119485 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1713684 | 1566565 | 2004502 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3610325 | 3610325 | 3610325 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3329643 | 3127238 | 3667629 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3237458 | 3068236 | 3534472 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1847103 | 1847103 | 1847103 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1702253 | 1590831 | 1913208 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1753063 | 1616495 | 2019205 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 7054882 | 7054882 | 7054882 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 7123562 | 6589949 | 9423755 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 8179201 | 7378971 | 10128407 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3079157 | 3079157 | 3079157 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1974349 | 1735967 | 2326348 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1752528 | 1603500 | 2021013 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 10091198 | 10091198 | 10091198 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 9999364 | 9406864 | 10714267 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 2157818 | 2157818 | 2157818 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1804386 | 1639308 | 2005699 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1746752 | 1614847 | 2000896 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 10392348 | 10392348 | 10392348 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 10848639 | 10199045 | 12536575 | 0 | 0 | 0 |
| apis | node | warm | 988127 | 988127 | 988127 | 665000 | 0 | 1 |
| apis | node | warm | 638262 | 467522 | 1001437 | 410625 | 0 | 1 |
| apis | node | warm | 428990 | 373720 | 589209 | 245362 | 0 | 1 |
| apis | node | warm | 360445 | 325208 | 467217 | 191911 | 0 | 1 |
| apis | node | warm | 346668 | 320799 | 444614 | 179183 | 0 | 1 |
| array_methods | node | warm | 812282 | 812282 | 812282 | 474000 | 0 | 1 |
| array_methods | node | warm | 619106 | 474401 | 818425 | 366737 | 0 | 1 |
| array_methods | node | warm | 467679 | 402986 | 698772 | 287572 | 0 | 1 |
| array_methods | node | warm | 392876 | 343753 | 562048 | 224378 | 0 | 1 |
| array_methods | node | warm | 388929 | 339054 | 543973 | 221434 | 0 | 1 |
| async | node | warm | 1187645 | 1187645 | 1187645 | 726000 | 0 | 1 |
| async | node | warm | 832871 | 525658 | 1205314 | 738278 | 0 | 1 |
| async | node | warm | 515067 | 434766 | 793693 | 333478 | 0 | 1 |
| async | node | warm | 416892 | 368149 | 563310 | 250100 | 0 | 1 |
| async | node | warm | 395061 | 365114 | 502755 | 233479 | 0 | 1 |
| for_of | node | warm | 798306 | 798306 | 798306 | 472000 | 0 | 1 |
| for_of | node | warm | 586068 | 445566 | 819316 | 368611 | 0 | 1 |
| for_of | node | warm | 409027 | 367338 | 592485 | 232432 | 0 | 1 |
| for_of | node | warm | 347540 | 316501 | 458575 | 185412 | 0 | 1 |
| for_of | node | warm | 364037 | 323885 | 491349 | 196643 | 0 | 1 |
| generics | node | warm | 852720 | 852720 | 852720 | 512000 | 0 | 1 |
| generics | node | warm | 604128 | 438784 | 1055981 | 404556 | 0 | 1 |
| generics | node | warm | 430238 | 369085 | 621440 | 244014 | 0 | 1 |
| generics | node | warm | 349924 | 312523 | 515815 | 186622 | 0 | 1 |
| generics | node | warm | 339835 | 310389 | 431750 | 176921 | 0 | 1 |
| microtasks | node | warm | 1097418 | 1097418 | 1097418 | 677000 | 0 | 1 |
| microtasks | node | warm | 608044 | 452510 | 833012 | 348562 | 0 | 1 |
| microtasks | node | warm | 417773 | 357639 | 566801 | 226504 | 0 | 1 |
| microtasks | node | warm | 340667 | 306553 | 445096 | 169979 | 0 | 1 |
| microtasks | node | warm | 324647 | 297986 | 417403 | 161377 | 0 | 1 |
| modules | node | warm | 1368059 | 1368059 | 1368059 | 1068000 | 0 | 2 |
| modules | node | warm | 932280 | 714677 | 1425021 | 752222 | 0 | 2 |
| modules | node | warm | 678329 | 591964 | 985225 | 518799 | 0 | 2 |
| modules | node | warm | 573580 | 514487 | 779796 | 419062 | 0 | 2 |
| modules | node | warm | 563440 | 510104 | 755525 | 409696 | 0 | 2 |
| ops | node | warm | 810625 | 810625 | 810625 | 515000 | 0 | 1 |
| ops | node | warm | 603307 | 452059 | 831454 | 347211 | 0 | 1 |
| ops | node | warm | 414096 | 370664 | 568409 | 234330 | 0 | 1 |
| ops | node | warm | 348127 | 320057 | 448041 | 180852 | 0 | 1 |
| ops | node | warm | 342160 | 314467 | 434786 | 177907 | 0 | 1 |
| promises | node | warm | 1022546 | 1022546 | 1022546 | 658000 | 0 | 1 |
| promises | node | warm | 531640 | 423685 | 897454 | 327111 | 0 | 1 |
| promises | node | warm | 410881 | 359563 | 581759 | 238718 | 0 | 1 |
| promises | node | warm | 339153 | 303596 | 447941 | 172898 | 0 | 1 |
| promises | node | warm | 332812 | 301974 | 469557 | 176617 | 0 | 1 |
| string_methods | node | warm | 856527 | 856527 | 856527 | 518000 | 0 | 1 |
| string_methods | node | warm | 612323 | 463269 | 770613 | 367895 | 0 | 1 |
| string_methods | node | warm | 423043 | 382025 | 579921 | 248550 | 0 | 1 |
| string_methods | node | warm | 366887 | 333273 | 478238 | 199904 | 0 | 1 |
| string_methods | node | warm | 359226 | 330218 | 459192 | 195277 | 0 | 1 |
| switch | node | warm | 956231 | 956231 | 956231 | 601000 | 0 | 1 |
| switch | node | warm | 532671 | 416161 | 823188 | 331278 | 0 | 1 |
| switch | node | warm | 413114 | 357743 | 537351 | 221654 | 0 | 1 |
| switch | node | warm | 339324 | 301182 | 445861 | 173071 | 0 | 1 |
| switch | node | warm | 336584 | 306082 | 451206 | 169286 | 0 | 1 |
| throws | node | warm | 789865 | 789865 | 789865 | 466000 | 0 | 1 |
| throws | node | warm | 692605 | 576724 | 992705 | 585611 | 0 | 1 |
| throws | node | warm | 417072 | 365569 | 572968 | 229093 | 0 | 1 |
| throws | node | warm | 343422 | 306442 | 510771 | 174640 | 0 | 1 |
| throws | node | warm | 326099 | 301453 | 418595 | 152474 | 0 | 1 |
| try_catch | node | warm | 777857 | 777857 | 777857 | 493000 | 0 | 1 |
| try_catch | node | warm | 642440 | 493898 | 952359 | 425450 | 0 | 1 |
| try_catch | node | warm | 422367 | 372106 | 621681 | 251265 | 0 | 1 |
| try_catch | node | warm | 366726 | 332562 | 463876 | 198656 | 0 | 1 |
| try_catch | node | warm | 355405 | 325538 | 470924 | 194703 | 0 | 1 |
| type_erasure | node | warm | 1087481 | 1087481 | 1087481 | 749000 | 0 | 1 |
| type_erasure | node | warm | 544054 | 404738 | 803496 | 311895 | 0 | 1 |
| type_erasure | node | warm | 402490 | 357339 | 601081 | 225092 | 0 | 1 |
| type_erasure | node | warm | 336750 | 306462 | 442490 | 173137 | 0 | 1 |
| type_erasure | node | warm | 330248 | 307283 | 415855 | 168776 | 0 | 1 |
| utilities | node | warm | 788788 | 788788 | 788788 | 520000 | 0 | 1 |
| utilities | node | warm | 614387 | 484790 | 773924 | 366389 | 0 | 1 |
| utilities | node | warm | 423064 | 373649 | 578594 | 250204 | 0 | 1 |
| utilities | node | warm | 368786 | 336088 | 464071 | 204851 | 0 | 1 |
| utilities | node | warm | 358170 | 331319 | 448252 | 195695 | 0 | 1 |
| apis | go | warm | 1978051 | 1978051 | 1978051 | 0 | 0 | 0 |
| apis | go | warm | 1751702 | 1625462 | 1911761 | 0 | 0 | 0 |
| apis | go | warm | 1767036 | 1647088 | 2000865 | 0 | 0 | 0 |
| array_methods | go | warm | 2009110 | 2009110 | 2009110 | 0 | 0 | 0 |
| array_methods | go | warm | 2137465 | 1946366 | 2699431 | 0 | 0 | 0 |
| array_methods | go | warm | 1986136 | 1826153 | 2264551 | 0 | 0 | 0 |
| async | go | warm | 2409591 | 2409591 | 2409591 | 0 | 0 | 0 |
| async | go | warm | 2349056 | 2164872 | 2776808 | 0 | 0 | 0 |
| async | go | warm | 2364670 | 2169049 | 2853359 | 0 | 0 | 0 |
| for_of | go | warm | 2181838 | 2181838 | 2181838 | 0 | 0 | 0 |
| for_of | go | warm | 2040159 | 1855034 | 2381958 | 0 | 0 | 0 |
| for_of | go | warm | 1893540 | 1738287 | 2171028 | 0 | 0 | 0 |
| generics | go | warm | 1764752 | 1764752 | 1764752 | 0 | 0 | 0 |
| generics | go | warm | 1740245 | 1628498 | 2033933 | 0 | 0 | 0 |
| generics | go | warm | 1750209 | 1623618 | 1951235 | 0 | 0 | 0 |
| microtasks | go | warm | 1604407 | 1604407 | 1604407 | 0 | 0 | 0 |
| microtasks | go | warm | 1684189 | 1571690 | 1904798 | 0 | 0 | 0 |
| microtasks | go | warm | 1654458 | 1558375 | 1832235 | 0 | 0 | 0 |
| modules | go | warm | 1611024 | 1611024 | 1611024 | 0 | 0 | 0 |
| modules | go | warm | 1650154 | 1554973 | 1784028 | 0 | 0 | 0 |
| modules | go | warm | 1668033 | 1561260 | 1836663 | 0 | 0 | 0 |
| ops | go | warm | 1942870 | 1942870 | 1942870 | 0 | 0 | 0 |
| ops | go | warm | 1902689 | 1734860 | 2213227 | 0 | 0 | 0 |
| ops | go | warm | 1926489 | 1752393 | 2354802 | 0 | 0 | 0 |
| promises | go | warm | 1903661 | 1903661 | 1903661 | 0 | 0 | 0 |
| promises | go | warm | 1852949 | 1695766 | 2112667 | 0 | 0 | 0 |
| promises | go | warm | 1810348 | 1669084 | 2103570 | 0 | 0 | 0 |
| string_methods | go | warm | 1859496 | 1859496 | 1859496 | 0 | 0 | 0 |
| string_methods | go | warm | 1881878 | 1750164 | 2065062 | 0 | 0 | 0 |
| string_methods | go | warm | 1860137 | 1723092 | 2074239 | 0 | 0 | 0 |
| switch | go | warm | 2102262 | 2102262 | 2102262 | 0 | 0 | 0 |
| switch | go | warm | 1804092 | 1641557 | 1997754 | 0 | 0 | 0 |
| switch | go | warm | 1697579 | 1582441 | 1910358 | 0 | 0 | 0 |
| throws | go | warm | 2122921 | 2122921 | 2122921 | 0 | 0 | 0 |
| throws | go | warm | 1823653 | 1678788 | 2051556 | 0 | 0 | 0 |
| throws | go | warm | 1785801 | 1657042 | 2016814 | 0 | 0 | 0 |
| try_catch | go | warm | 2028323 | 2028323 | 2028323 | 0 | 0 | 0 |
| try_catch | go | warm | 2060923 | 1889915 | 2408814 | 0 | 0 | 0 |
| try_catch | go | warm | 1963770 | 1809126 | 2261455 | 0 | 0 | 0 |
| type_erasure | go | warm | 1855168 | 1855168 | 1855168 | 0 | 0 | 0 |
| type_erasure | go | warm | 1881458 | 1736447 | 2174905 | 0 | 0 | 0 |
| type_erasure | go | warm | 1894924 | 1749603 | 2117101 | 0 | 0 | 0 |
| utilities | go | warm | 2267055 | 2267055 | 2267055 | 0 | 0 | 0 |
| utilities | go | warm | 1933967 | 1817491 | 2130275 | 0 | 0 | 0 |
| utilities | go | warm | 1981774 | 1813479 | 2342894 | 0 | 0 | 0 |
| fib | node | warm-scaled | 22497659 | 0 | 0 | 0 | 42266 | 2 |
| fib | node | warm-scaled | 22260905 | 0 | 0 | 0 | 42878 | 2 |
| fib | node | warm-scaled | 21740481 | 0 | 0 | 0 | 42230 | 2 |
| fib | node | warm-scaled | 21612543 | 0 | 0 | 0 | 42038 | 2 |
| array | node | warm-scaled | 757323 | 0 | 0 | 0 | 190 | 2 |
| array | node | warm-scaled | 455130 | 0 | 0 | 0 | -310 | 2 |
| array | node | warm-scaled | 412163 | 0 | 0 | 0 | -53 | 2 |
| array | node | warm-scaled | 380769 | 0 | 0 | 0 | 30 | 2 |
| array | node | warm-scaled | 371706 | 0 | 0 | 0 | 25 | 2 |
| string | node | warm-scaled | 1052069 | 0 | 0 | 0 | 532 | 2 |
| string | node | warm-scaled | 726369 | 0 | 0 | 0 | 376 | 2 |
| string | node | warm-scaled | 667067 | 0 | 0 | 0 | 525 | 2 |
| string | node | warm-scaled | 625347 | 0 | 0 | 0 | 524 | 2 |
| string | node | warm-scaled | 714917 | 0 | 0 | 0 | 717 | 2 |
| json | node | warm-scaled | 4222794 | 0 | 0 | 0 | 4620 | 2 |
| json | node | warm-scaled | 2778276 | 0 | 0 | 0 | 3638 | 2 |
| json | node | warm-scaled | 2250634 | 0 | 0 | 0 | 3523 | 2 |
| json | node | warm-scaled | 2183247 | 0 | 0 | 0 | 3553 | 2 |
| json | node | warm-scaled | 2227000 | 0 | 0 | 0 | 3624 | 2 |
| promises | node | warm-scaled | 1058139 | 0 | 0 | 0 | 822 | 2 |
| promises | node | warm-scaled | 646087 | 0 | 0 | 0 | 113 | 2 |
| promises | node | warm-scaled | 532421 | 0 | 0 | 0 | 224 | 2 |
| promises | node | warm-scaled | 469311 | 0 | 0 | 0 | 203 | 2 |
| promises | node | warm-scaled | 462098 | 0 | 0 | 0 | 213 | 2 |
| fib | go | warm-scaled | 1278125548 | 0 | 0 | 0 | 2553386 | 0 |
| array | go | warm-scaled | 3678175 | 0 | 0 | 0 | 2878 | 0 |
| array | go | warm-scaled | 3256434 | 0 | 0 | 0 | 3264 | 0 |
| array | go | warm-scaled | 3434963 | 0 | 0 | 0 | 3314 | 0 |
| string | go | warm-scaled | 8392497 | 0 | 0 | 0 | 11013 | 0 |
| string | go | warm-scaled | 7646912 | 0 | 0 | 0 | 11372 | 0 |
| json | go | warm-scaled | 10375338 | 0 | 0 | 0 | 16422 | 0 |
| json | go | warm-scaled | 10842486 | 0 | 0 | 0 | 17261 | 0 |
| promises | go | warm-scaled | 10867919 | 0 | 0 | 0 | 17306 | 0 |
| promises | go | warm-scaled | 11377728 | 0 | 0 | 0 | 19298 | 0 |
| apis | go | hot | 365269 | 365269 | 365269 | 55000 | 0 | 0 |
| apis | go | hot | 254609 | 218796 | 301477 | 26480 | 0 | 0 |
| apis | go | hot | 270294 | 231284 | 299299 | 25166 | 0 | 0 |
| array_methods | go | hot | 443712 | 443712 | 443712 | 95000 | 0 | 0 |
| array_methods | go | hot | 316361 | 286805 | 410039 | 102110 | 0 | 0 |
| array_methods | go | hot | 311702 | 272778 | 379567 | 78930 | 0 | 0 |
| async | go | hot | 806350 | 806350 | 806350 | 431000 | 0 | 0 |
| async | go | hot | 517778 | 421601 | 686113 | 286670 | 0 | 0 |
| async | go | hot | 500831 | 410880 | 663961 | 245817 | 0 | 0 |
| for_of | go | hot | 494189 | 494189 | 494189 | 109000 | 0 | 0 |
| for_of | go | hot | 330156 | 285301 | 462519 | 103810 | 0 | 0 |
| for_of | go | hot | 323299 | 277732 | 408185 | 83493 | 0 | 0 |
| generics | go | hot | 389961 | 389961 | 389961 | 61000 | 0 | 0 |
| generics | go | hot | 262729 | 229116 | 295557 | 19070 | 0 | 0 |
| generics | go | hot | 269737 | 231860 | 302334 | 18233 | 0 | 0 |
| microtasks | go | hot | 355695 | 355695 | 355695 | 13000 | 0 | 0 |
| microtasks | go | hot | 265254 | 228555 | 292651 | 8820 | 0 | 0 |
| microtasks | go | hot | 273225 | 230552 | 307353 | 9418 | 0 | 0 |
| modules | go | hot | 400169 | 400169 | 400169 | 22000 | 0 | 0 |
| modules | go | hot | 259337 | 216461 | 298782 | 7680 | 0 | 0 |
| modules | go | hot | 266416 | 220740 | 299484 | 7631 | 0 | 0 |
| ops | go | hot | 348392 | 348392 | 348392 | 34000 | 0 | 0 |
| ops | go | hot | 279907 | 233243 | 331735 | 37840 | 0 | 0 |
| ops | go | hot | 274196 | 233955 | 314427 | 33715 | 0 | 0 |
| promises | go | hot | 401963 | 401963 | 401963 | 35000 | 0 | 0 |
| promises | go | hot | 260185 | 223945 | 301703 | 22200 | 0 | 0 |
| promises | go | hot | 268315 | 231219 | 301523 | 18981 | 0 | 0 |
| string_methods | go | hot | 448441 | 448441 | 448441 | 135000 | 0 | 0 |
| string_methods | go | hot | 320428 | 288453 | 412268 | 107800 | 0 | 0 |
| string_methods | go | hot | 312724 | 274932 | 391904 | 86857 | 0 | 0 |
| switch | go | hot | 445241 | 445241 | 445241 | 17000 | 0 | 0 |
| switch | go | hot | 256842 | 214703 | 304453 | 10170 | 0 | 0 |
| switch | go | hot | 267227 | 225669 | 299339 | 9699 | 0 | 0 |
| throws | go | hot | 342120 | 342120 | 342120 | 43000 | 0 | 0 |
| throws | go | hot | 261757 | 234741 | 309227 | 18890 | 0 | 0 |
| throws | go | hot | 287356 | 241799 | 348297 | 15671 | 0 | 0 |
| try_catch | go | hot | 540837 | 540837 | 540837 | 78000 | 0 | 0 |
| try_catch | go | hot | 407043 | 306993 | 528804 | 118660 | 0 | 0 |
| try_catch | go | hot | 405315 | 323304 | 532431 | 110944 | 0 | 0 |
| type_erasure | go | hot | 633032 | 633032 | 633032 | 82000 | 0 | 0 |
| type_erasure | go | hot | 351102 | 307108 | 434014 | 48200 | 0 | 0 |
| type_erasure | go | hot | 353301 | 301623 | 431374 | 46903 | 0 | 0 |
| utilities | go | hot | 397675 | 397675 | 397675 | 88000 | 0 | 0 |
| utilities | go | hot | 394249 | 339835 | 482271 | 97540 | 0 | 0 |
| utilities | go | hot | 353857 | 294424 | 434295 | 80234 | 0 | 0 |
| utilities | go | hot | 308035 | 267368 | 374862 | 68472 | 0 | 0 |
| fib | go | hot-scaled | 1246592218 | 0 | 0 | 0 | 2493331 | 0 |
| array | go | hot-scaled | 1765929 | 0 | 0 | 0 | 2644 | 0 |
| array | go | hot-scaled | 1704672 | 0 | 0 | 0 | 2871 | 0 |
| array | go | hot-scaled | 1657688 | 0 | 0 | 0 | 2778 | 0 |
| string | go | hot-scaled | 5232391 | 0 | 0 | 0 | 9666 | 0 |
| string | go | hot-scaled | 4152967 | 0 | 0 | 0 | 7775 | 0 |
| string | go | hot-scaled | 4099995 | 0 | 0 | 0 | 7674 | 0 |
| json | go | hot-scaled | 6821445 | 0 | 0 | 0 | 12691 | 0 |
| json | go | hot-scaled | 6482650 | 0 | 0 | 0 | 12414 | 0 |
| json | go | hot-scaled | 6306882 | 0 | 0 | 0 | 12066 | 0 |
| promises | go | hot-scaled | 8553905 | 0 | 0 | 0 | 16078 | 0 |
| promises | go | hot-scaled | 6280191 | 0 | 0 | 0 | 12036 | 0 |
| promises | go | hot-scaled | 6481583 | 0 | 0 | 0 | 12438 | 0 |
