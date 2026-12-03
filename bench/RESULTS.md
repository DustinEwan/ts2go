# Benchmark results

- Generated: 2026-12-03T20:19:24Z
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
| apis | node | cold | 190303737 | 190303737 | 190303737 | 125201000 | 0 | 1 |
| array_methods | node | cold | 204145734 | 204145734 | 204145734 | 139280000 | 0 | 1 |
| async | node | cold | 216658456 | 216658456 | 216658456 | 149869000 | 0 | 1 |
| for_of | node | cold | 197057052 | 197057052 | 197057052 | 128786000 | 0 | 1 |
| generics | node | cold | 195705024 | 195705024 | 195705024 | 128121000 | 0 | 1 |
| microtasks | node | cold | 180934975 | 180934975 | 180934975 | 115747000 | 0 | 1 |
| modules | node | cold | 205825074 | 205825074 | 205825074 | 139954000 | 0 | 2 |
| ops | node | cold | 199258382 | 199258382 | 199258382 | 127324000 | 0 | 1 |
| promises | node | cold | 187118017 | 187118017 | 187118017 | 122996000 | 0 | 1 |
| string_methods | node | cold | 199269634 | 199269634 | 199269634 | 133183000 | 0 | 1 |
| switch | node | cold | 182637388 | 182637388 | 182637388 | 118262000 | 0 | 1 |
| throws | node | cold | 187462116 | 187462116 | 187462116 | 116117000 | 0 | 1 |
| try_catch | node | cold | 203619661 | 203619661 | 203619661 | 134831000 | 0 | 1 |
| type_erasure | node | cold | 196378614 | 196378614 | 196378614 | 128558000 | 0 | 1 |
| utilities | node | cold | 210026917 | 210026917 | 210026917 | 146689000 | 0 | 1 |
| scaled-fib-1 | node | cold | 201211793 | 201211793 | 201211793 | 136164000 | 0 | 1 |
| scaled-fib-500 | node | cold | 227855514 | 227855514 | 227855514 | 159837000 | 0 | 1 |
| scaled-array-1 | node | cold | 198846491 | 198846491 | 198846491 | 132181000 | 0 | 1 |
| scaled-array-500 | node | cold | 199827223 | 199827223 | 199827223 | 131566000 | 0 | 1 |
| scaled-string-1 | node | cold | 193009856 | 193009856 | 193009856 | 129248000 | 0 | 1 |
| scaled-string-500 | node | cold | 194443354 | 194443354 | 194443354 | 127593000 | 0 | 1 |
| scaled-json-1 | node | cold | 198457422 | 198457422 | 198457422 | 130446000 | 0 | 1 |
| scaled-json-500 | node | cold | 198957787 | 198957787 | 198957787 | 132294000 | 0 | 1 |
| scaled-promises-1 | node | cold | 203152428 | 203152428 | 203152428 | 138676000 | 0 | 1 |
| scaled-promises-500 | node | cold | 198482674 | 198482674 | 198482674 | 135389000 | 0 | 1 |
| apis | go | cold | 2239599 | 2239599 | 2239599 | 0 | 0 | 0 |
| array_methods | go | cold | 1989934 | 1989934 | 1989934 | 0 | 0 | 0 |
| async | go | cold | 2556696 | 2556696 | 2556696 | 0 | 0 | 0 |
| for_of | go | cold | 2126353 | 2126353 | 2126353 | 0 | 0 | 0 |
| generics | go | cold | 1783137 | 1783137 | 1783137 | 0 | 0 | 0 |
| microtasks | go | cold | 1945810 | 1945810 | 1945810 | 0 | 0 | 0 |
| modules | go | cold | 1696582 | 1696582 | 1696582 | 0 | 0 | 0 |
| ops | go | cold | 1793301 | 1793301 | 1793301 | 0 | 0 | 0 |
| promises | go | cold | 1805800 | 1805800 | 1805800 | 0 | 0 | 0 |
| string_methods | go | cold | 1843586 | 1843586 | 1843586 | 0 | 0 | 0 |
| switch | go | cold | 1896031 | 1896031 | 1896031 | 0 | 0 | 0 |
| throws | go | cold | 1830521 | 1830521 | 1830521 | 0 | 0 | 0 |
| try_catch | go | cold | 2144818 | 2144818 | 2144818 | 0 | 0 | 0 |
| type_erasure | go | cold | 1920997 | 1920997 | 1920997 | 0 | 0 | 0 |
| utilities | go | cold | 1884504 | 1884504 | 1884504 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1667702 | 1667702 | 1667702 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 11585272 | 11585272 | 11585272 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1849947 | 1849947 | 1849947 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 2049673 | 2049673 | 2049673 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1859812 | 1859812 | 1859812 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2225701 | 2225701 | 2225701 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1795114 | 1795114 | 1795114 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4054204 | 4054204 | 4054204 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1774575 | 1774575 | 1774575 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2355178 | 2355178 | 2355178 | 0 | 0 | 0 |
| apis | node | warm | 906953 | 906953 | 906953 | 555000 | 0 | 1 |
| array_methods | node | warm | 1134836 | 1134836 | 1134836 | 546000 | 0 | 1 |
| async | node | warm | 943181 | 943181 | 943181 | 639000 | 0 | 1 |
| for_of | node | warm | 777877 | 777877 | 777877 | 506000 | 0 | 1 |
| generics | node | warm | 954298 | 954298 | 954298 | 589000 | 0 | 1 |
| microtasks | node | warm | 725678 | 725678 | 725678 | 469000 | 0 | 1 |
| modules | node | warm | 1308335 | 1308335 | 1308335 | 1033000 | 0 | 2 |
| ops | node | warm | 685361 | 685361 | 685361 | 421000 | 0 | 1 |
| promises | node | warm | 821880 | 821880 | 821880 | 491000 | 0 | 1 |
| string_methods | node | warm | 1002664 | 1002664 | 1002664 | 662000 | 0 | 1 |
| switch | node | warm | 774601 | 774601 | 774601 | 497000 | 0 | 1 |
| throws | node | warm | 833978 | 833978 | 833978 | 464000 | 0 | 1 |
| try_catch | node | warm | 919356 | 919356 | 919356 | 559000 | 0 | 1 |
| type_erasure | node | warm | 1053420 | 1053420 | 1053420 | 708000 | 0 | 1 |
| utilities | node | warm | 860494 | 860494 | 860494 | 563000 | 0 | 1 |
| apis | go | warm | 1813369 | 1813369 | 1813369 | 0 | 0 | 0 |
| array_methods | go | warm | 1858539 | 1858539 | 1858539 | 0 | 0 | 0 |
| async | go | warm | 2213789 | 2213789 | 2213789 | 0 | 0 | 0 |
| for_of | go | warm | 2113403 | 2113403 | 2113403 | 0 | 0 | 0 |
| generics | go | warm | 1702523 | 1702523 | 1702523 | 0 | 0 | 0 |
| microtasks | go | warm | 1672637 | 1672637 | 1672637 | 0 | 0 | 0 |
| modules | go | warm | 2021259 | 2021259 | 2021259 | 0 | 0 | 0 |
| ops | go | warm | 2425342 | 2425342 | 2425342 | 0 | 0 | 0 |
| promises | go | warm | 1722847 | 1722847 | 1722847 | 0 | 0 | 0 |
| string_methods | go | warm | 1885736 | 1885736 | 1885736 | 0 | 0 | 0 |
| switch | go | warm | 1624340 | 1624340 | 1624340 | 0 | 0 | 0 |
| throws | go | warm | 1736117 | 1736117 | 1736117 | 0 | 0 | 0 |
| try_catch | go | warm | 1833712 | 1833712 | 1833712 | 0 | 0 | 0 |
| type_erasure | go | warm | 1732164 | 1732164 | 1732164 | 0 | 0 | 0 |
| utilities | go | warm | 1707858 | 1707858 | 1707858 | 0 | 0 | 0 |
| fib | node | warm-scaled | 22017236 | 0 | 0 | 0 | 41683 | 2 |
| array | node | warm-scaled | 648627 | 0 | 0 | 0 | 15 | 2 |
| string | node | warm-scaled | 1041463 | 0 | 0 | 0 | 839 | 2 |
| json | node | warm-scaled | 2634263 | 0 | 0 | 0 | 3857 | 2 |
| promises | node | warm-scaled | 1077005 | 0 | 0 | 0 | 417 | 2 |
| fib | go | warm-scaled | 11268210 | 0 | 0 | 0 | 18344 | 0 |
| array | go | warm-scaled | 2024720 | 0 | 0 | 0 | 448 | 0 |
| string | go | warm-scaled | 2310394 | 0 | 0 | 0 | 1057 | 0 |
| json | go | warm-scaled | 4136335 | 0 | 0 | 0 | 4757 | 0 |
| promises | go | warm-scaled | 2257452 | 0 | 0 | 0 | 803 | 0 |
| apis | go | hot | 369597 | 369597 | 369597 | 46000 | 0 | 0 |
| array_methods | go | hot | 514422 | 514422 | 514422 | 147000 | 0 | 0 |
| async | go | hot | 675914 | 675914 | 675914 | 337000 | 0 | 0 |
| for_of | go | hot | 343753 | 343753 | 343753 | 78000 | 0 | 0 |
| generics | go | hot | 386018 | 386018 | 386018 | 35000 | 0 | 0 |
| microtasks | go | hot | 357579 | 357579 | 357579 | 19000 | 0 | 0 |
| modules | go | hot | 345210 | 345210 | 345210 | 17000 | 0 | 0 |
| ops | go | hot | 382370 | 382370 | 382370 | 30000 | 0 | 0 |
| promises | go | hot | 340953 | 340953 | 340953 | 31000 | 0 | 0 |
| string_methods | go | hot | 264031 | 264031 | 264031 | 53000 | 0 | 0 |
| switch | go | hot | 373084 | 373084 | 373084 | 20000 | 0 | 0 |
| throws | go | hot | 329651 | 329651 | 329651 | 41000 | 0 | 0 |
| try_catch | go | hot | 389239 | 389239 | 389239 | 90000 | 0 | 0 |
| type_erasure | go | hot | 469722 | 469722 | 469722 | 54000 | 0 | 0 |
| utilities | go | hot | 280332 | 280332 | 280332 | 41000 | 0 | 0 |
| fib | go | hot-scaled | 10544064 | 0 | 0 | 0 | 20216 | 0 |
| array | go | hot-scaled | 562208 | 0 | 0 | 0 | 460 | 0 |
| string | go | hot-scaled | 680002 | 0 | 0 | 0 | 660 | 0 |
| json | go | hot-scaled | 3454916 | 0 | 0 | 0 | 6043 | 0 |
| promises | go | hot-scaled | 831705 | 0 | 0 | 0 | 980 | 0 |
