# Benchmark results

- Generated: 2026-12-03T21:19:58Z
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
| apis | node | cold | 195177951 | 195177951 | 195177951 | 128600000 | 0 | 1 |
| apis | node | cold | 191707829 | 189782971 | 202044652 | 128519167 | 0 | 1 |
| apis | node | cold | 195966930 | 195966930 | 195966930 | 131286000 | 0 | 1 |
| apis | node | cold | 196585709 | 195116058 | 200659431 | 129100167 | 0 | 1 |
| apis | node | cold | 194397955 | 194397955 | 194397955 | 128542000 | 0 | 1 |
| apis | node | cold | 195280320 | 192731534 | 199335747 | 130005000 | 0 | 1 |
| apis | node | cold | 195221803 | 195221803 | 195221803 | 128119000 | 0 | 1 |
| apis | node | cold | 197332151 | 190565010 | 199173122 | 128093167 | 0 | 1 |
| apis | node | cold | 193755815 | 193755815 | 193755815 | 127054000 | 0 | 1 |
| apis | node | cold | 197343372 | 196490843 | 199843155 | 131383167 | 0 | 1 |
| array_methods | node | cold | 201740193 | 201740193 | 201740193 | 133862000 | 0 | 1 |
| array_methods | node | cold | 202848473 | 199915067 | 206346931 | 137464250 | 0 | 1 |
| array_methods | node | cold | 206590865 | 203224640 | 207306970 | 137919800 | 0 | 1 |
| array_methods | node | cold | 203654769 | 203654769 | 203654769 | 135931000 | 0 | 1 |
| array_methods | node | cold | 204728298 | 202008397 | 209088839 | 138002000 | 0 | 1 |
| array_methods | node | cold | 204718805 | 203746643 | 207617550 | 138190400 | 0 | 1 |
| array_methods | node | cold | 199921925 | 199921925 | 199921925 | 132842000 | 0 | 1 |
| array_methods | node | cold | 203891172 | 201040174 | 204764161 | 135122500 | 0 | 1 |
| array_methods | node | cold | 205948410 | 203436655 | 206945879 | 138388800 | 0 | 1 |
| array_methods | node | cold | 203005705 | 203005705 | 203005705 | 136764000 | 0 | 1 |
| array_methods | node | cold | 203983433 | 203319001 | 206040570 | 138452250 | 0 | 1 |
| array_methods | node | cold | 205634429 | 200704065 | 206652803 | 136971000 | 0 | 1 |
| array_methods | node | cold | 205262608 | 205262608 | 205262608 | 139390000 | 0 | 1 |
| array_methods | node | cold | 201009229 | 199312473 | 204700279 | 135650500 | 0 | 1 |
| array_methods | node | cold | 205437442 | 201099035 | 205654522 | 135499400 | 0 | 1 |
| async | node | cold | 216383921 | 216383921 | 216383921 | 156124000 | 0 | 1 |
| async | node | cold | 216476156 | 214789557 | 216838299 | 150192250 | 0 | 1 |
| async | node | cold | 218158010 | 217358151 | 223756893 | 154039400 | 0 | 1 |
| async | node | cold | 219820607 | 219820607 | 219820607 | 151410000 | 0 | 1 |
| async | node | cold | 218782465 | 216818546 | 222394489 | 153157000 | 0 | 1 |
| async | node | cold | 219045921 | 216222424 | 220287128 | 153614600 | 0 | 1 |
| async | node | cold | 220650809 | 220650809 | 220650809 | 151646000 | 0 | 1 |
| async | node | cold | 219283177 | 215968446 | 220497843 | 154704750 | 0 | 1 |
| async | node | cold | 218637575 | 217730222 | 221919113 | 153091000 | 0 | 1 |
| async | node | cold | 216282532 | 216282532 | 216282532 | 148551000 | 0 | 1 |
| async | node | cold | 217977276 | 216789310 | 219936459 | 151848000 | 0 | 1 |
| async | node | cold | 218791734 | 215667782 | 221187570 | 153954600 | 0 | 1 |
| async | node | cold | 218860495 | 218860495 | 218860495 | 154188000 | 0 | 1 |
| async | node | cold | 217555085 | 213506087 | 219957569 | 152253000 | 0 | 1 |
| async | node | cold | 216262677 | 209325929 | 219812880 | 151592600 | 0 | 1 |
| for_of | node | cold | 198273839 | 198273839 | 198273839 | 131484000 | 0 | 1 |
| for_of | node | cold | 196515595 | 194642472 | 200786151 | 129959167 | 0 | 1 |
| for_of | node | cold | 196263090 | 196263090 | 196263090 | 130981000 | 0 | 1 |
| for_of | node | cold | 194309500 | 192134926 | 197448312 | 128641000 | 0 | 1 |
| for_of | node | cold | 196715865 | 196715865 | 196715865 | 131801000 | 0 | 1 |
| for_of | node | cold | 194646771 | 193955008 | 200246662 | 129598000 | 0 | 1 |
| for_of | node | cold | 196581646 | 196581646 | 196581646 | 127806000 | 0 | 1 |
| for_of | node | cold | 197673279 | 195346711 | 211771275 | 135088667 | 0 | 1 |
| for_of | node | cold | 202176269 | 202176269 | 202176269 | 133242000 | 0 | 1 |
| for_of | node | cold | 192611049 | 190764934 | 201054262 | 128868000 | 0 | 1 |
| for_of | node | cold | 194921497 | 194331892 | 197807748 | 130177833 | 0 | 1 |
| generics | node | cold | 196219206 | 196219206 | 196219206 | 131417000 | 0 | 1 |
| generics | node | cold | 194289462 | 191429204 | 198453077 | 128842667 | 0 | 1 |
| generics | node | cold | 193406755 | 193406755 | 193406755 | 126091000 | 0 | 1 |
| generics | node | cold | 195892807 | 191508816 | 201594640 | 130309833 | 0 | 1 |
| generics | node | cold | 199126623 | 199126623 | 199126623 | 131085000 | 0 | 1 |
| generics | node | cold | 194467685 | 190234275 | 208843476 | 130690167 | 0 | 1 |
| generics | node | cold | 196502019 | 196502019 | 196502019 | 128148000 | 0 | 1 |
| generics | node | cold | 194949014 | 189363757 | 199383807 | 128538500 | 0 | 1 |
| generics | node | cold | 205254286 | 205254286 | 205254286 | 133968000 | 0 | 1 |
| generics | node | cold | 194158127 | 193283137 | 194784748 | 128916750 | 0 | 1 |
| generics | node | cold | 193640074 | 191215154 | 201647902 | 129227833 | 0 | 1 |
| microtasks | node | cold | 185510340 | 185510340 | 185510340 | 117846000 | 0 | 1 |
| microtasks | node | cold | 185432232 | 184875910 | 190225574 | 119963167 | 0 | 1 |
| microtasks | node | cold | 180045061 | 180045061 | 180045061 | 117549000 | 0 | 1 |
| microtasks | node | cold | 183596355 | 180497220 | 191562514 | 118276500 | 0 | 1 |
| microtasks | node | cold | 186685191 | 186685191 | 186685191 | 121981000 | 0 | 1 |
| microtasks | node | cold | 183773141 | 177856334 | 187058415 | 117570000 | 0 | 1 |
| microtasks | node | cold | 185637797 | 185637797 | 185637797 | 118534000 | 0 | 1 |
| microtasks | node | cold | 181966865 | 177686172 | 193862657 | 116354333 | 0 | 1 |
| microtasks | node | cold | 181289189 | 181289189 | 181289189 | 117626000 | 0 | 1 |
| microtasks | node | cold | 183157994 | 179895348 | 188902693 | 116892667 | 0 | 1 |
| modules | node | cold | 204351532 | 204351532 | 204351532 | 138036000 | 0 | 2 |
| modules | node | cold | 201350358 | 200640583 | 206567360 | 136601000 | 0 | 2 |
| modules | node | cold | 204372156 | 202231656 | 205763744 | 138171800 | 0 | 2 |
| modules | node | cold | 203345366 | 203345366 | 203345366 | 138077000 | 0 | 2 |
| modules | node | cold | 201264390 | 200057177 | 208991434 | 136081250 | 0 | 2 |
| modules | node | cold | 204062844 | 202032623 | 205796096 | 136777600 | 0 | 2 |
| modules | node | cold | 205276944 | 205276944 | 205276944 | 139058000 | 0 | 2 |
| modules | node | cold | 205490009 | 203796167 | 206644521 | 139156250 | 0 | 2 |
| modules | node | cold | 202753757 | 201707796 | 208973340 | 138527800 | 0 | 2 |
| modules | node | cold | 204877186 | 204877186 | 204877186 | 138291000 | 0 | 2 |
| modules | node | cold | 202184251 | 199802972 | 204494253 | 137550750 | 0 | 2 |
| modules | node | cold | 202681519 | 201806342 | 206733825 | 137537200 | 0 | 2 |
| modules | node | cold | 207370364 | 207370364 | 207370364 | 138330000 | 0 | 2 |
| modules | node | cold | 204321674 | 198868789 | 210776984 | 137235000 | 0 | 2 |
| modules | node | cold | 202475879 | 201149785 | 205291796 | 136648200 | 0 | 2 |
| ops | node | cold | 195004786 | 195004786 | 195004786 | 126944000 | 0 | 1 |
| ops | node | cold | 191547801 | 188378151 | 205656529 | 128646500 | 0 | 1 |
| ops | node | cold | 198527385 | 198527385 | 198527385 | 130869000 | 0 | 1 |
| ops | node | cold | 192947103 | 191025433 | 194304711 | 127613667 | 0 | 1 |
| ops | node | cold | 192758596 | 192758596 | 192758596 | 125718000 | 0 | 1 |
| ops | node | cold | 189830103 | 187709797 | 198195661 | 127115833 | 0 | 1 |
| ops | node | cold | 188923122 | 188923122 | 188923122 | 124124000 | 0 | 1 |
| ops | node | cold | 193530455 | 192802192 | 195211072 | 127189667 | 0 | 1 |
| ops | node | cold | 192577411 | 192577411 | 192577411 | 126017000 | 0 | 1 |
| ops | node | cold | 192446297 | 190689220 | 194467720 | 127452500 | 0 | 1 |
| promises | node | cold | 186237631 | 186237631 | 186237631 | 122463000 | 0 | 1 |
| promises | node | cold | 186503366 | 182927246 | 194532944 | 123018000 | 0 | 1 |
| promises | node | cold | 186762303 | 186762303 | 186762303 | 121953000 | 0 | 1 |
| promises | node | cold | 192653155 | 188923122 | 194126904 | 123933667 | 0 | 1 |
| promises | node | cold | 194013905 | 194013905 | 194013905 | 126999000 | 0 | 1 |
| promises | node | cold | 189037583 | 187128434 | 197128679 | 123071000 | 0 | 1 |
| promises | node | cold | 185581159 | 185581159 | 185581159 | 120308000 | 0 | 1 |
| promises | node | cold | 186934881 | 182639348 | 190494000 | 121185667 | 0 | 1 |
| promises | node | cold | 188853935 | 188853935 | 188853935 | 125180000 | 0 | 1 |
| promises | node | cold | 187507152 | 183474617 | 191540541 | 122438833 | 0 | 1 |
| string_methods | node | cold | 199608476 | 199608476 | 199608476 | 135294000 | 0 | 1 |
| string_methods | node | cold | 198864459 | 197168517 | 200964487 | 131868167 | 0 | 1 |
| string_methods | node | cold | 194559418 | 194559418 | 194559418 | 129797000 | 0 | 1 |
| string_methods | node | cold | 199092432 | 195424676 | 202870050 | 132828167 | 0 | 1 |
| string_methods | node | cold | 199553737 | 199553737 | 199553737 | 130833000 | 0 | 1 |
| string_methods | node | cold | 196167197 | 191608059 | 200089826 | 131643833 | 0 | 1 |
| string_methods | node | cold | 196978643 | 196978643 | 196978643 | 127560000 | 0 | 1 |
| string_methods | node | cold | 196780571 | 193422514 | 201968243 | 131540667 | 0 | 1 |
| string_methods | node | cold | 191484493 | 191484493 | 191484493 | 128204000 | 0 | 1 |
| string_methods | node | cold | 196012151 | 190762242 | 201692490 | 131435667 | 0 | 1 |
| switch | node | cold | 181821864 | 181821864 | 181821864 | 116029000 | 0 | 1 |
| switch | node | cold | 183203954 | 178692646 | 189029804 | 118506667 | 0 | 1 |
| switch | node | cold | 186485302 | 186485302 | 186485302 | 120131000 | 0 | 1 |
| switch | node | cold | 186476144 | 175849970 | 188019740 | 119058833 | 0 | 1 |
| switch | node | cold | 185948713 | 185948713 | 185948713 | 118937000 | 0 | 1 |
| switch | node | cold | 185915995 | 177648515 | 199922038 | 120338500 | 0 | 1 |
| switch | node | cold | 179131150 | 179131150 | 179131150 | 115872000 | 0 | 1 |
| switch | node | cold | 183800533 | 180626745 | 187320218 | 118452000 | 0 | 1 |
| switch | node | cold | 180695346 | 180695346 | 180695346 | 115512000 | 0 | 1 |
| switch | node | cold | 185892586 | 184340263 | 190755245 | 119776000 | 0 | 1 |
| throws | node | cold | 181526950 | 181526950 | 181526950 | 114037000 | 0 | 1 |
| throws | node | cold | 182207077 | 175902534 | 185408692 | 113179667 | 0 | 1 |
| throws | node | cold | 181496668 | 181496668 | 181496668 | 114822000 | 0 | 1 |
| throws | node | cold | 180927415 | 178721468 | 183319579 | 112866000 | 0 | 1 |
| throws | node | cold | 184587570 | 184587570 | 184587570 | 113704000 | 0 | 1 |
| throws | node | cold | 181205386 | 179675501 | 188071214 | 114433000 | 0 | 1 |
| throws | node | cold | 184301436 | 184301436 | 184301436 | 111825000 | 0 | 1 |
| throws | node | cold | 179614425 | 175924129 | 185126322 | 113280000 | 0 | 1 |
| throws | node | cold | 175318488 | 175318488 | 175318488 | 112214000 | 0 | 1 |
| throws | node | cold | 179055324 | 177440538 | 188022031 | 112891667 | 0 | 1 |
| try_catch | node | cold | 204638673 | 204638673 | 204638673 | 135473000 | 0 | 1 |
| try_catch | node | cold | 200985739 | 199236192 | 203848691 | 134491500 | 0 | 1 |
| try_catch | node | cold | 204217317 | 197093297 | 206026928 | 135753600 | 0 | 1 |
| try_catch | node | cold | 194521083 | 194521083 | 194521083 | 131605000 | 0 | 1 |
| try_catch | node | cold | 201720902 | 199680211 | 208032712 | 136444333 | 0 | 1 |
| try_catch | node | cold | 199793264 | 199793264 | 199793264 | 131115000 | 0 | 1 |
| try_catch | node | cold | 197975163 | 195576888 | 205882118 | 134113000 | 0 | 1 |
| try_catch | node | cold | 199230806 | 199230806 | 199230806 | 136216000 | 0 | 1 |
| try_catch | node | cold | 200309445 | 196777357 | 205768472 | 136022000 | 0 | 1 |
| try_catch | node | cold | 208243923 | 208243923 | 208243923 | 141687000 | 0 | 1 |
| try_catch | node | cold | 200609470 | 198836789 | 203326566 | 135126750 | 0 | 1 |
| try_catch | node | cold | 198996687 | 194104302 | 200592452 | 133031400 | 0 | 1 |
| try_catch | node | cold | 200404645 | 199886776 | 219596553 | 139077333 | 0 | 1 |
| type_erasure | node | cold | 193759271 | 193759271 | 193759271 | 126016000 | 0 | 1 |
| type_erasure | node | cold | 190319134 | 188945613 | 202346954 | 128420667 | 0 | 1 |
| type_erasure | node | cold | 198638612 | 198638612 | 198638612 | 128502000 | 0 | 1 |
| type_erasure | node | cold | 192602464 | 190378300 | 197417664 | 128635000 | 0 | 1 |
| type_erasure | node | cold | 195213858 | 195213858 | 195213858 | 129162000 | 0 | 1 |
| type_erasure | node | cold | 196189100 | 194827906 | 198576054 | 129575000 | 0 | 1 |
| type_erasure | node | cold | 197623986 | 197623986 | 197623986 | 130436000 | 0 | 1 |
| type_erasure | node | cold | 191416572 | 190575660 | 196008643 | 126299667 | 0 | 1 |
| type_erasure | node | cold | 193657844 | 193657844 | 193657844 | 126874000 | 0 | 1 |
| type_erasure | node | cold | 194532214 | 191049445 | 199309006 | 127600333 | 0 | 1 |
| utilities | node | cold | 213469988 | 213469988 | 213469988 | 145385000 | 0 | 1 |
| utilities | node | cold | 210072807 | 207421351 | 216063615 | 143906000 | 0 | 1 |
| utilities | node | cold | 207586420 | 205867545 | 223042508 | 144124600 | 0 | 1 |
| utilities | node | cold | 210255147 | 210255147 | 210255147 | 145655000 | 0 | 1 |
| utilities | node | cold | 210729864 | 206906704 | 213237998 | 143570000 | 0 | 1 |
| utilities | node | cold | 211304933 | 204930456 | 215222000 | 144211800 | 0 | 1 |
| utilities | node | cold | 206904019 | 206904019 | 206904019 | 142285000 | 0 | 1 |
| utilities | node | cold | 210369585 | 210267206 | 217691590 | 145982500 | 0 | 1 |
| utilities | node | cold | 210737119 | 209793933 | 217788024 | 145757800 | 0 | 1 |
| utilities | node | cold | 215365568 | 215365568 | 215365568 | 149612000 | 0 | 1 |
| utilities | node | cold | 210238055 | 206827443 | 213899195 | 145208750 | 0 | 1 |
| utilities | node | cold | 210852863 | 207691826 | 214440501 | 143205600 | 0 | 1 |
| utilities | node | cold | 213724312 | 213724312 | 213724312 | 143242000 | 0 | 1 |
| utilities | node | cold | 210482305 | 210033226 | 220704969 | 146904500 | 0 | 1 |
| utilities | node | cold | 209689733 | 206645104 | 210980836 | 143319200 | 0 | 1 |
| scaled-fib-1 | node | cold | 201686661 | 201686661 | 201686661 | 137608000 | 0 | 1 |
| scaled-fib-1 | node | cold | 199438332 | 198171385 | 205361721 | 134159500 | 0 | 1 |
| scaled-fib-1 | node | cold | 197868296 | 196660888 | 201479910 | 133076400 | 0 | 1 |
| scaled-fib-1 | node | cold | 201260964 | 196844317 | 207325140 | 132615000 | 0 | 1 |
| scaled-fib-1 | node | cold | 203479979 | 203479979 | 203479979 | 136921000 | 0 | 1 |
| scaled-fib-1 | node | cold | 198334537 | 198226682 | 199155194 | 132788000 | 0 | 1 |
| scaled-fib-1 | node | cold | 199644589 | 196370302 | 202586242 | 134356833 | 0 | 1 |
| scaled-fib-1 | node | cold | 198079212 | 198079212 | 198079212 | 131733000 | 0 | 1 |
| scaled-fib-1 | node | cold | 197770990 | 196167206 | 204388188 | 132622833 | 0 | 1 |
| scaled-fib-1 | node | cold | 204079739 | 204079739 | 204079739 | 138579000 | 0 | 1 |
| scaled-fib-1 | node | cold | 199124587 | 198797206 | 200541858 | 133877000 | 0 | 1 |
| scaled-fib-1 | node | cold | 199413049 | 191757776 | 215387132 | 133023000 | 0 | 1 |
| scaled-fib-1 | node | cold | 206257253 | 206257253 | 206257253 | 132251000 | 0 | 1 |
| scaled-fib-1 | node | cold | 195171771 | 193404654 | 197148560 | 131629500 | 0 | 1 |
| scaled-fib-1 | node | cold | 198787808 | 194165099 | 204807430 | 134186333 | 0 | 1 |
| scaled-fib-500 | node | cold | 219361288 | 219361288 | 219361288 | 152247000 | 0 | 1 |
| scaled-fib-500 | node | cold | 218165208 | 215304624 | 224140185 | 152926500 | 0 | 1 |
| scaled-fib-500 | node | cold | 219243625 | 218871358 | 226122279 | 154376600 | 0 | 1 |
| scaled-fib-500 | node | cold | 221031986 | 221031986 | 221031986 | 151415000 | 0 | 1 |
| scaled-fib-500 | node | cold | 218875196 | 218307493 | 226696159 | 153191750 | 0 | 1 |
| scaled-fib-500 | node | cold | 220506849 | 219395259 | 222602785 | 154829600 | 0 | 1 |
| scaled-fib-500 | node | cold | 217856470 | 217856470 | 217856470 | 153795000 | 0 | 1 |
| scaled-fib-500 | node | cold | 216049099 | 214815201 | 216900185 | 151790000 | 0 | 1 |
| scaled-fib-500 | node | cold | 220154953 | 215519520 | 222347688 | 153427000 | 0 | 1 |
| scaled-fib-500 | node | cold | 218334065 | 218334065 | 218334065 | 152242000 | 0 | 1 |
| scaled-fib-500 | node | cold | 221309486 | 218585252 | 226524932 | 155048000 | 0 | 1 |
| scaled-fib-500 | node | cold | 220022618 | 218822883 | 224856773 | 155642600 | 0 | 1 |
| scaled-fib-500 | node | cold | 220805499 | 220805499 | 220805499 | 154593000 | 0 | 1 |
| scaled-fib-500 | node | cold | 221598324 | 216778296 | 223569849 | 154091750 | 0 | 1 |
| scaled-fib-500 | node | cold | 220820468 | 218412134 | 225251913 | 154009200 | 0 | 1 |
| scaled-array-1 | node | cold | 197512583 | 197512583 | 197512583 | 133926000 | 0 | 1 |
| scaled-array-1 | node | cold | 197500539 | 194643774 | 200586430 | 133481167 | 0 | 1 |
| scaled-array-1 | node | cold | 201043407 | 201043407 | 201043407 | 133218000 | 0 | 1 |
| scaled-array-1 | node | cold | 198516589 | 193967595 | 200263347 | 132190750 | 0 | 1 |
| scaled-array-1 | node | cold | 198463075 | 197208797 | 203231424 | 133557000 | 0 | 1 |
| scaled-array-1 | node | cold | 195519159 | 195519159 | 195519159 | 128104000 | 0 | 1 |
| scaled-array-1 | node | cold | 194783691 | 192910063 | 201001620 | 130166500 | 0 | 1 |
| scaled-array-1 | node | cold | 203466746 | 203466746 | 203466746 | 137090000 | 0 | 1 |
| scaled-array-1 | node | cold | 196670731 | 196328079 | 203977886 | 132892250 | 0 | 1 |
| scaled-array-1 | node | cold | 199370843 | 195346366 | 201978765 | 132122600 | 0 | 1 |
| scaled-array-1 | node | cold | 198297659 | 195136758 | 205720125 | 132993667 | 0 | 1 |
| scaled-array-1 | node | cold | 201487161 | 201487161 | 201487161 | 132762000 | 0 | 1 |
| scaled-array-1 | node | cold | 200083893 | 198446433 | 211591495 | 135869750 | 0 | 1 |
| scaled-array-1 | node | cold | 200156871 | 199512010 | 205635931 | 133258800 | 0 | 1 |
| scaled-array-500 | node | cold | 198016540 | 198016540 | 198016540 | 131829000 | 0 | 1 |
| scaled-array-500 | node | cold | 206565681 | 202957705 | 242791398 | 145897167 | 0 | 1 |
| scaled-array-500 | node | cold | 196818375 | 196818375 | 196818375 | 129546000 | 0 | 1 |
| scaled-array-500 | node | cold | 206713136 | 200213839 | 219523534 | 138102500 | 0 | 1 |
| scaled-array-500 | node | cold | 198745515 | 198745515 | 198745515 | 132050000 | 0 | 1 |
| scaled-array-500 | node | cold | 200465957 | 199128523 | 208059488 | 134557333 | 0 | 1 |
| scaled-array-500 | node | cold | 196568421 | 196568421 | 196568421 | 133586000 | 0 | 1 |
| scaled-array-500 | node | cold | 197298737 | 194988780 | 204086503 | 133925667 | 0 | 1 |
| scaled-array-500 | node | cold | 200207327 | 200207327 | 200207327 | 132333000 | 0 | 1 |
| scaled-array-500 | node | cold | 198881102 | 193392389 | 203385085 | 132832750 | 0 | 1 |
| scaled-array-500 | node | cold | 200161716 | 195102802 | 209076390 | 132908167 | 0 | 1 |
| scaled-string-1 | node | cold | 190639160 | 190639160 | 190639160 | 126139000 | 0 | 1 |
| scaled-string-1 | node | cold | 194499938 | 192696122 | 195199691 | 127460833 | 0 | 1 |
| scaled-string-1 | node | cold | 195452938 | 195452938 | 195452938 | 130717000 | 0 | 1 |
| scaled-string-1 | node | cold | 192410961 | 189891722 | 215006165 | 129057500 | 0 | 1 |
| scaled-string-1 | node | cold | 191987101 | 191987101 | 191987101 | 123628000 | 0 | 1 |
| scaled-string-1 | node | cold | 190515355 | 188751566 | 201684891 | 127664500 | 0 | 1 |
| scaled-string-1 | node | cold | 192321956 | 192321956 | 192321956 | 127943000 | 0 | 1 |
| scaled-string-1 | node | cold | 190784838 | 187290752 | 207664233 | 128162833 | 0 | 1 |
| scaled-string-1 | node | cold | 195518217 | 195518217 | 195518217 | 126744000 | 0 | 1 |
| scaled-string-1 | node | cold | 193874610 | 187854612 | 194832935 | 126724000 | 0 | 1 |
| scaled-string-500 | node | cold | 193829669 | 193829669 | 193829669 | 126648000 | 0 | 1 |
| scaled-string-500 | node | cold | 194399041 | 190562050 | 212303043 | 129024000 | 0 | 1 |
| scaled-string-500 | node | cold | 198720280 | 198720280 | 198720280 | 128318000 | 0 | 1 |
| scaled-string-500 | node | cold | 193703188 | 191113404 | 201337778 | 128906667 | 0 | 1 |
| scaled-string-500 | node | cold | 194124323 | 194124323 | 194124323 | 131315000 | 0 | 1 |
| scaled-string-500 | node | cold | 193356921 | 191117378 | 196655420 | 128429667 | 0 | 1 |
| scaled-string-500 | node | cold | 197131514 | 197131514 | 197131514 | 130643000 | 0 | 1 |
| scaled-string-500 | node | cold | 192565833 | 191769448 | 198360513 | 128395000 | 0 | 1 |
| scaled-string-500 | node | cold | 196027317 | 196027317 | 196027317 | 130438000 | 0 | 1 |
| scaled-string-500 | node | cold | 196125228 | 191386895 | 200327694 | 129001333 | 0 | 1 |
| scaled-json-1 | node | cold | 193571785 | 193571785 | 193571785 | 127955000 | 0 | 1 |
| scaled-json-1 | node | cold | 196931119 | 195478551 | 202285368 | 130831000 | 0 | 1 |
| scaled-json-1 | node | cold | 198595178 | 198595178 | 198595178 | 129404000 | 0 | 1 |
| scaled-json-1 | node | cold | 196125123 | 190349961 | 200769800 | 131464500 | 0 | 1 |
| scaled-json-1 | node | cold | 195091621 | 195091621 | 195091621 | 132250000 | 0 | 1 |
| scaled-json-1 | node | cold | 196996803 | 194373051 | 200781220 | 130594667 | 0 | 1 |
| scaled-json-1 | node | cold | 200389812 | 200389812 | 200389812 | 133251000 | 0 | 1 |
| scaled-json-1 | node | cold | 197695401 | 194441174 | 199323988 | 132499500 | 0 | 1 |
| scaled-json-1 | node | cold | 197870653 | 190047821 | 205540148 | 131605833 | 0 | 1 |
| scaled-json-1 | node | cold | 191570594 | 191570594 | 191570594 | 129360000 | 0 | 1 |
| scaled-json-1 | node | cold | 195482043 | 192819486 | 201401963 | 131093167 | 0 | 1 |
| scaled-json-500 | node | cold | 205926491 | 205926491 | 205926491 | 139462000 | 0 | 1 |
| scaled-json-500 | node | cold | 196785843 | 196767799 | 198263163 | 132754000 | 0 | 1 |
| scaled-json-500 | node | cold | 199661809 | 195326056 | 209932060 | 133744667 | 0 | 1 |
| scaled-json-500 | node | cold | 197353380 | 197353380 | 197353380 | 131997000 | 0 | 1 |
| scaled-json-500 | node | cold | 194736261 | 190582883 | 200001014 | 130097667 | 0 | 1 |
| scaled-json-500 | node | cold | 199062763 | 199062763 | 199062763 | 132922000 | 0 | 1 |
| scaled-json-500 | node | cold | 196970765 | 195073972 | 202937636 | 131156833 | 0 | 1 |
| scaled-json-500 | node | cold | 199016064 | 199016064 | 199016064 | 133501000 | 0 | 1 |
| scaled-json-500 | node | cold | 199406059 | 196223364 | 212709884 | 133918500 | 0 | 1 |
| scaled-json-500 | node | cold | 197204924 | 197204924 | 197204924 | 130883000 | 0 | 1 |
| scaled-json-500 | node | cold | 197157749 | 191510896 | 199878026 | 130378000 | 0 | 1 |
| scaled-promises-1 | node | cold | 203379550 | 203379550 | 203379550 | 137177000 | 0 | 1 |
| scaled-promises-1 | node | cold | 199600514 | 198230858 | 204749172 | 134734000 | 0 | 1 |
| scaled-promises-1 | node | cold | 202493843 | 198710503 | 204937479 | 133738000 | 0 | 1 |
| scaled-promises-1 | node | cold | 198392835 | 198392835 | 198392835 | 135590000 | 0 | 1 |
| scaled-promises-1 | node | cold | 202675199 | 199666394 | 203620127 | 136891500 | 0 | 1 |
| scaled-promises-1 | node | cold | 202729731 | 202729731 | 202729731 | 134119000 | 0 | 1 |
| scaled-promises-1 | node | cold | 199065232 | 198844138 | 204478868 | 136315000 | 0 | 1 |
| scaled-promises-1 | node | cold | 200466854 | 198731488 | 209895970 | 136973800 | 0 | 1 |
| scaled-promises-1 | node | cold | 201166613 | 201166613 | 201166613 | 133207000 | 0 | 1 |
| scaled-promises-1 | node | cold | 200833216 | 197372167 | 203328338 | 134998000 | 0 | 1 |
| scaled-promises-1 | node | cold | 198459702 | 197805099 | 205483250 | 136659400 | 0 | 1 |
| scaled-promises-1 | node | cold | 197440983 | 197440983 | 197440983 | 135365000 | 0 | 1 |
| scaled-promises-1 | node | cold | 201014444 | 198506290 | 207884015 | 135075167 | 0 | 1 |
| scaled-promises-500 | node | cold | 197347040 | 197347040 | 197347040 | 133895000 | 0 | 1 |
| scaled-promises-500 | node | cold | 201448087 | 197837571 | 204454316 | 135557333 | 0 | 1 |
| scaled-promises-500 | node | cold | 202429120 | 202429120 | 202429120 | 137015000 | 0 | 1 |
| scaled-promises-500 | node | cold | 198581557 | 196791204 | 206466688 | 135931750 | 0 | 1 |
| scaled-promises-500 | node | cold | 202545841 | 199840308 | 206272899 | 135891600 | 0 | 1 |
| scaled-promises-500 | node | cold | 204031437 | 204031437 | 204031437 | 137988000 | 0 | 1 |
| scaled-promises-500 | node | cold | 202240831 | 202083337 | 210666167 | 137095000 | 0 | 1 |
| scaled-promises-500 | node | cold | 197632665 | 196374466 | 201514192 | 133002200 | 0 | 1 |
| scaled-promises-500 | node | cold | 202535827 | 200819602 | 207942795 | 137760167 | 0 | 1 |
| scaled-promises-500 | node | cold | 202835942 | 202835942 | 202835942 | 135433000 | 0 | 1 |
| scaled-promises-500 | node | cold | 200583393 | 198197573 | 203795975 | 135868000 | 0 | 1 |
| scaled-promises-500 | node | cold | 202406336 | 201172758 | 203496406 | 135427400 | 0 | 1 |
| scaled-promises-500 | node | cold | 199973946 | 199973946 | 199973946 | 137468000 | 0 | 1 |
| scaled-promises-500 | node | cold | 199824863 | 198776713 | 202198701 | 136695250 | 0 | 1 |
| scaled-promises-500 | node | cold | 201407218 | 200195527 | 212234545 | 137191000 | 0 | 1 |
| apis | go | cold | 1969600 | 1969600 | 1969600 | 0 | 0 | 0 |
| apis | go | cold | 1717482 | 1619536 | 1872401 | 0 | 0 | 0 |
| apis | go | cold | 1740811 | 1624074 | 1965989 | 0 | 0 | 0 |
| apis | go | cold | 1716164 | 1716164 | 1716164 | 0 | 0 | 0 |
| apis | go | cold | 1718895 | 1616109 | 1852008 | 0 | 0 | 0 |
| apis | go | cold | 1725967 | 1615798 | 1906756 | 0 | 0 | 0 |
| apis | go | cold | 1981618 | 1981618 | 1981618 | 0 | 0 | 0 |
| apis | go | cold | 1763684 | 1652558 | 2031738 | 0 | 0 | 0 |
| apis | go | cold | 1740871 | 1624746 | 1972415 | 0 | 0 | 0 |
| apis | go | cold | 1829429 | 1829429 | 1829429 | 0 | 0 | 0 |
| apis | go | cold | 1710945 | 1622741 | 1833683 | 0 | 0 | 0 |
| apis | go | cold | 1742143 | 1617767 | 1983216 | 0 | 0 | 0 |
| apis | go | cold | 1822096 | 1822096 | 1822096 | 0 | 0 | 0 |
| apis | go | cold | 1726879 | 1610208 | 1873533 | 0 | 0 | 0 |
| apis | go | cold | 1713614 | 1606125 | 1857477 | 0 | 0 | 0 |
| array_methods | go | cold | 2570632 | 2570632 | 2570632 | 0 | 0 | 0 |
| array_methods | go | cold | 1852748 | 1737149 | 1959942 | 0 | 0 | 0 |
| array_methods | go | cold | 1825918 | 1707708 | 2022221 | 0 | 0 | 0 |
| array_methods | go | cold | 1945760 | 1945760 | 1945760 | 0 | 0 | 0 |
| array_methods | go | cold | 1800383 | 1702553 | 2016064 | 0 | 0 | 0 |
| array_methods | go | cold | 1819535 | 1702839 | 2025998 | 0 | 0 | 0 |
| array_methods | go | cold | 1875883 | 1875883 | 1875883 | 0 | 0 | 0 |
| array_methods | go | cold | 1772586 | 1677225 | 1890364 | 0 | 0 | 0 |
| array_methods | go | cold | 1807172 | 1699627 | 1989919 | 0 | 0 | 0 |
| array_methods | go | cold | 1848736 | 1848736 | 1848736 | 0 | 0 | 0 |
| array_methods | go | cold | 1827421 | 1712603 | 2126112 | 0 | 0 | 0 |
| array_methods | go | cold | 1824054 | 1709135 | 2056160 | 0 | 0 | 0 |
| array_methods | go | cold | 1906009 | 1906009 | 1906009 | 0 | 0 | 0 |
| array_methods | go | cold | 1813118 | 1703616 | 2006029 | 0 | 0 | 0 |
| array_methods | go | cold | 1817062 | 1710217 | 2020412 | 0 | 0 | 0 |
| async | go | cold | 2751345 | 2751345 | 2751345 | 0 | 0 | 0 |
| async | go | cold | 2079805 | 1937995 | 2346055 | 0 | 0 | 0 |
| async | go | cold | 2075872 | 1913865 | 2336742 | 0 | 0 | 0 |
| async | go | cold | 2220361 | 2220361 | 2220361 | 0 | 0 | 0 |
| async | go | cold | 2083817 | 1932860 | 2316614 | 0 | 0 | 0 |
| async | go | cold | 2042824 | 1911450 | 2229284 | 0 | 0 | 0 |
| async | go | cold | 2497984 | 2497984 | 2497984 | 0 | 0 | 0 |
| async | go | cold | 2055153 | 1897563 | 2223582 | 0 | 0 | 0 |
| async | go | cold | 2066971 | 1911205 | 2289132 | 0 | 0 | 0 |
| async | go | cold | 2317811 | 2317811 | 2317811 | 0 | 0 | 0 |
| async | go | cold | 2057177 | 1933076 | 2259937 | 0 | 0 | 0 |
| async | go | cold | 2059832 | 1929374 | 2271730 | 0 | 0 | 0 |
| async | go | cold | 2097374 | 2097374 | 2097374 | 0 | 0 | 0 |
| async | go | cold | 2027641 | 1918594 | 2225186 | 0 | 0 | 0 |
| async | go | cold | 2059271 | 1923003 | 2243631 | 0 | 0 | 0 |
| for_of | go | cold | 2294323 | 2294323 | 2294323 | 0 | 0 | 0 |
| for_of | go | cold | 1859967 | 1752443 | 2052528 | 0 | 0 | 0 |
| for_of | go | cold | 1841864 | 1744869 | 2032274 | 0 | 0 | 0 |
| for_of | go | cold | 1908574 | 1908574 | 1908574 | 0 | 0 | 0 |
| for_of | go | cold | 1891257 | 1768198 | 2066460 | 0 | 0 | 0 |
| for_of | go | cold | 1844739 | 1733407 | 2012827 | 0 | 0 | 0 |
| for_of | go | cold | 2193000 | 2193000 | 2193000 | 0 | 0 | 0 |
| for_of | go | cold | 1839609 | 1720868 | 2094864 | 0 | 0 | 0 |
| for_of | go | cold | 1834724 | 1735170 | 2051035 | 0 | 0 | 0 |
| for_of | go | cold | 1949613 | 1949613 | 1949613 | 0 | 0 | 0 |
| for_of | go | cold | 1831253 | 1710509 | 2011701 | 0 | 0 | 0 |
| for_of | go | cold | 1828768 | 1724620 | 2043962 | 0 | 0 | 0 |
| for_of | go | cold | 1783743 | 1783743 | 1783743 | 0 | 0 | 0 |
| for_of | go | cold | 1857177 | 1733803 | 2078428 | 0 | 0 | 0 |
| for_of | go | cold | 1839634 | 1732265 | 2031063 | 0 | 0 | 0 |
| generics | go | cold | 2560272 | 2560272 | 2560272 | 0 | 0 | 0 |
| generics | go | cold | 1696542 | 1607081 | 1845921 | 0 | 0 | 0 |
| generics | go | cold | 1689849 | 1594167 | 1841267 | 0 | 0 | 0 |
| generics | go | cold | 1628844 | 1628844 | 1628844 | 0 | 0 | 0 |
| generics | go | cold | 1714762 | 1614131 | 1886868 | 0 | 0 | 0 |
| generics | go | cold | 1700540 | 1601351 | 1864376 | 0 | 0 | 0 |
| generics | go | cold | 1867080 | 1867080 | 1867080 | 0 | 0 | 0 |
| generics | go | cold | 1710109 | 1579149 | 1911966 | 0 | 0 | 0 |
| generics | go | cold | 1692399 | 1604547 | 1862807 | 0 | 0 | 0 |
| generics | go | cold | 1630302 | 1630302 | 1630302 | 0 | 0 | 0 |
| generics | go | cold | 1690220 | 1604607 | 1844418 | 0 | 0 | 0 |
| generics | go | cold | 1697900 | 1602704 | 1852103 | 0 | 0 | 0 |
| generics | go | cold | 1637594 | 1637594 | 1637594 | 0 | 0 | 0 |
| generics | go | cold | 1763444 | 1631013 | 1946016 | 0 | 0 | 0 |
| generics | go | cold | 1708805 | 1603891 | 1905433 | 0 | 0 | 0 |
| microtasks | go | cold | 2163418 | 2163418 | 2163418 | 0 | 0 | 0 |
| microtasks | go | cold | 1644548 | 1547835 | 1827606 | 0 | 0 | 0 |
| microtasks | go | cold | 1662732 | 1565814 | 1852453 | 0 | 0 | 0 |
| microtasks | go | cold | 1685140 | 1685140 | 1685140 | 0 | 0 | 0 |
| microtasks | go | cold | 1669927 | 1570974 | 1832817 | 0 | 0 | 0 |
| microtasks | go | cold | 1652834 | 1560463 | 1786273 | 0 | 0 | 0 |
| microtasks | go | cold | 1716980 | 1716980 | 1716980 | 0 | 0 | 0 |
| microtasks | go | cold | 1718233 | 1589633 | 1839383 | 0 | 0 | 0 |
| microtasks | go | cold | 1655219 | 1567997 | 1804938 | 0 | 0 | 0 |
| microtasks | go | cold | 1678087 | 1678087 | 1678087 | 0 | 0 | 0 |
| microtasks | go | cold | 1643867 | 1576278 | 1755754 | 0 | 0 | 0 |
| microtasks | go | cold | 1666429 | 1572796 | 1834995 | 0 | 0 | 0 |
| microtasks | go | cold | 1709417 | 1709417 | 1709417 | 0 | 0 | 0 |
| microtasks | go | cold | 1684364 | 1581624 | 1815272 | 0 | 0 | 0 |
| microtasks | go | cold | 1652584 | 1561896 | 1795861 | 0 | 0 | 0 |
| modules | go | cold | 2421187 | 2421187 | 2421187 | 0 | 0 | 0 |
| modules | go | cold | 1656646 | 1552604 | 1859407 | 0 | 0 | 0 |
| modules | go | cold | 1645585 | 1565854 | 1806570 | 0 | 0 | 0 |
| modules | go | cold | 1774210 | 1774210 | 1774210 | 0 | 0 | 0 |
| modules | go | cold | 1634284 | 1543811 | 1751476 | 0 | 0 | 0 |
| modules | go | cold | 1648997 | 1552424 | 1810518 | 0 | 0 | 0 |
| modules | go | cold | 1561590 | 1561590 | 1561590 | 0 | 0 | 0 |
| modules | go | cold | 1608479 | 1538853 | 1751326 | 0 | 0 | 0 |
| modules | go | cold | 1630597 | 1542054 | 1785692 | 0 | 0 | 0 |
| modules | go | cold | 1526865 | 1526865 | 1526865 | 0 | 0 | 0 |
| modules | go | cold | 1677401 | 1554828 | 1888877 | 0 | 0 | 0 |
| modules | go | cold | 1633833 | 1547694 | 1777811 | 0 | 0 | 0 |
| modules | go | cold | 1661816 | 1661816 | 1661816 | 0 | 0 | 0 |
| modules | go | cold | 1659055 | 1551836 | 1784123 | 0 | 0 | 0 |
| modules | go | cold | 1661285 | 1553910 | 1835871 | 0 | 0 | 0 |
| ops | go | cold | 2732775 | 2732775 | 2732775 | 0 | 0 | 0 |
| ops | go | cold | 1717892 | 1615513 | 1819440 | 0 | 0 | 0 |
| ops | go | cold | 1724856 | 1617977 | 1884809 | 0 | 0 | 0 |
| ops | go | cold | 1617577 | 1617577 | 1617577 | 0 | 0 | 0 |
| ops | go | cold | 1735872 | 1624325 | 1921535 | 0 | 0 | 0 |
| ops | go | cold | 1725853 | 1609031 | 1890525 | 0 | 0 | 0 |
| ops | go | cold | 1656410 | 1656410 | 1656410 | 0 | 0 | 0 |
| ops | go | cold | 1723579 | 1630692 | 1899196 | 0 | 0 | 0 |
| ops | go | cold | 1727385 | 1620828 | 1913203 | 0 | 0 | 0 |
| ops | go | cold | 1857914 | 1857914 | 1857914 | 0 | 0 | 0 |
| ops | go | cold | 1754041 | 1632350 | 1903434 | 0 | 0 | 0 |
| ops | go | cold | 1735751 | 1626995 | 1902774 | 0 | 0 | 0 |
| ops | go | cold | 1950995 | 1950995 | 1950995 | 0 | 0 | 0 |
| ops | go | cold | 1762287 | 1650269 | 1969856 | 0 | 0 | 0 |
| ops | go | cold | 1735170 | 1615739 | 1906596 | 0 | 0 | 0 |
| promises | go | cold | 2883241 | 2883241 | 2883241 | 0 | 0 | 0 |
| promises | go | cold | 1675512 | 1583322 | 1853194 | 0 | 0 | 0 |
| promises | go | cold | 1693421 | 1593526 | 1870302 | 0 | 0 | 0 |
| promises | go | cold | 1778587 | 1778587 | 1778587 | 0 | 0 | 0 |
| promises | go | cold | 1735426 | 1589764 | 1978007 | 0 | 0 | 0 |
| promises | go | cold | 1673649 | 1579710 | 1836082 | 0 | 0 | 0 |
| promises | go | cold | 1743255 | 1743255 | 1743255 | 0 | 0 | 0 |
| promises | go | cold | 1700870 | 1590921 | 1843962 | 0 | 0 | 0 |
| promises | go | cold | 1683817 | 1583231 | 1834594 | 0 | 0 | 0 |
| promises | go | cold | 1713274 | 1713274 | 1713274 | 0 | 0 | 0 |
| promises | go | cold | 1680942 | 1592319 | 1818623 | 0 | 0 | 0 |
| promises | go | cold | 1678669 | 1596567 | 1847448 | 0 | 0 | 0 |
| promises | go | cold | 1664230 | 1664230 | 1664230 | 0 | 0 | 0 |
| promises | go | cold | 1682830 | 1597964 | 1866034 | 0 | 0 | 0 |
| promises | go | cold | 1680046 | 1581368 | 1838086 | 0 | 0 | 0 |
| string_methods | go | cold | 2953283 | 2953283 | 2953283 | 0 | 0 | 0 |
| string_methods | go | cold | 1822928 | 1669010 | 2042469 | 0 | 0 | 0 |
| string_methods | go | cold | 1809532 | 1687204 | 1994543 | 0 | 0 | 0 |
| string_methods | go | cold | 1929746 | 1929746 | 1929746 | 0 | 0 | 0 |
| string_methods | go | cold | 1811004 | 1666205 | 2006251 | 0 | 0 | 0 |
| string_methods | go | cold | 1818674 | 1683432 | 2064951 | 0 | 0 | 0 |
| string_methods | go | cold | 1710779 | 1710779 | 1710779 | 0 | 0 | 0 |
| string_methods | go | cold | 1783823 | 1664300 | 1999602 | 0 | 0 | 0 |
| string_methods | go | cold | 1799557 | 1673077 | 2006711 | 0 | 0 | 0 |
| string_methods | go | cold | 1628863 | 1628863 | 1628863 | 0 | 0 | 0 |
| string_methods | go | cold | 1783287 | 1664009 | 1991052 | 0 | 0 | 0 |
| string_methods | go | cold | 1778844 | 1668293 | 1984008 | 0 | 0 | 0 |
| string_methods | go | cold | 1840956 | 1840956 | 1840956 | 0 | 0 | 0 |
| string_methods | go | cold | 1754221 | 1665909 | 1937890 | 0 | 0 | 0 |
| string_methods | go | cold | 1801857 | 1675267 | 2049356 | 0 | 0 | 0 |
| switch | go | cold | 2447719 | 2447719 | 2447719 | 0 | 0 | 0 |
| switch | go | cold | 1674910 | 1560584 | 1898125 | 0 | 0 | 0 |
| switch | go | cold | 1635086 | 1540576 | 1774860 | 0 | 0 | 0 |
| switch | go | cold | 1800680 | 1800680 | 1800680 | 0 | 0 | 0 |
| switch | go | cold | 1622416 | 1540635 | 1772681 | 0 | 0 | 0 |
| switch | go | cold | 1644023 | 1552618 | 1792003 | 0 | 0 | 0 |
| switch | go | cold | 1635040 | 1635040 | 1635040 | 0 | 0 | 0 |
| switch | go | cold | 1651777 | 1549287 | 1752177 | 0 | 0 | 0 |
| switch | go | cold | 1661375 | 1559462 | 1846272 | 0 | 0 | 0 |
| switch | go | cold | 1769611 | 1769611 | 1769611 | 0 | 0 | 0 |
| switch | go | cold | 1651416 | 1564661 | 1804091 | 0 | 0 | 0 |
| switch | go | cold | 1645505 | 1548666 | 1801701 | 0 | 0 | 0 |
| switch | go | cold | 1711480 | 1711480 | 1711480 | 0 | 0 | 0 |
| switch | go | cold | 1647038 | 1569080 | 1777475 | 0 | 0 | 0 |
| switch | go | cold | 1673578 | 1567005 | 1858165 | 0 | 0 | 0 |
| throws | go | cold | 2847558 | 2847558 | 2847558 | 0 | 0 | 0 |
| throws | go | cold | 1687776 | 1614541 | 1835626 | 0 | 0 | 0 |
| throws | go | cold | 1683106 | 1586548 | 1843912 | 0 | 0 | 0 |
| throws | go | cold | 1977635 | 1977635 | 1977635 | 0 | 0 | 0 |
| throws | go | cold | 1701481 | 1601436 | 1819000 | 0 | 0 | 0 |
| throws | go | cold | 1676609 | 1583738 | 1833035 | 0 | 0 | 0 |
| throws | go | cold | 1892589 | 1892589 | 1892589 | 0 | 0 | 0 |
| throws | go | cold | 1722150 | 1603194 | 1949131 | 0 | 0 | 0 |
| throws | go | cold | 1681042 | 1585957 | 1815377 | 0 | 0 | 0 |
| throws | go | cold | 1724605 | 1724605 | 1724605 | 0 | 0 | 0 |
| throws | go | cold | 1688912 | 1598205 | 1877716 | 0 | 0 | 0 |
| throws | go | cold | 1680747 | 1591317 | 1846496 | 0 | 0 | 0 |
| throws | go | cold | 1664211 | 1664211 | 1664211 | 0 | 0 | 0 |
| throws | go | cold | 1687233 | 1594553 | 1833862 | 0 | 0 | 0 |
| throws | go | cold | 1678503 | 1584615 | 1811891 | 0 | 0 | 0 |
| try_catch | go | cold | 2456987 | 2456987 | 2456987 | 0 | 0 | 0 |
| try_catch | go | cold | 1847097 | 1710248 | 2058108 | 0 | 0 | 0 |
| try_catch | go | cold | 1828072 | 1713354 | 2051686 | 0 | 0 | 0 |
| try_catch | go | cold | 1718824 | 1718824 | 1718824 | 0 | 0 | 0 |
| try_catch | go | cold | 1918373 | 1745905 | 2182680 | 0 | 0 | 0 |
| try_catch | go | cold | 1811400 | 1702919 | 1975682 | 0 | 0 | 0 |
| try_catch | go | cold | 2467852 | 2467852 | 2467852 | 0 | 0 | 0 |
| try_catch | go | cold | 1799988 | 1710719 | 1922721 | 0 | 0 | 0 |
| try_catch | go | cold | 1804331 | 1702148 | 1982155 | 0 | 0 | 0 |
| try_catch | go | cold | 1849642 | 1849642 | 1849642 | 0 | 0 | 0 |
| try_catch | go | cold | 1811510 | 1705579 | 2061580 | 0 | 0 | 0 |
| try_catch | go | cold | 1819165 | 1703145 | 2026293 | 0 | 0 | 0 |
| try_catch | go | cold | 2138902 | 2138902 | 2138902 | 0 | 0 | 0 |
| try_catch | go | cold | 1816294 | 1727035 | 1971058 | 0 | 0 | 0 |
| try_catch | go | cold | 1810593 | 1698721 | 2027816 | 0 | 0 | 0 |
| type_erasure | go | cold | 2465107 | 2465107 | 2465107 | 0 | 0 | 0 |
| type_erasure | go | cold | 1749336 | 1615798 | 1882260 | 0 | 0 | 0 |
| type_erasure | go | cold | 1732600 | 1625251 | 1889979 | 0 | 0 | 0 |
| type_erasure | go | cold | 1776538 | 1776538 | 1776538 | 0 | 0 | 0 |
| type_erasure | go | cold | 1758950 | 1659862 | 1961505 | 0 | 0 | 0 |
| type_erasure | go | cold | 1744989 | 1641952 | 1911515 | 0 | 0 | 0 |
| type_erasure | go | cold | 1723804 | 1723804 | 1723804 | 0 | 0 | 0 |
| type_erasure | go | cold | 1757558 | 1649027 | 1947429 | 0 | 0 | 0 |
| type_erasure | go | cold | 1751953 | 1646176 | 1963288 | 0 | 0 | 0 |
| type_erasure | go | cold | 1782855 | 1782855 | 1782855 | 0 | 0 | 0 |
| type_erasure | go | cold | 1726118 | 1636597 | 1907808 | 0 | 0 | 0 |
| type_erasure | go | cold | 1756046 | 1648981 | 1958750 | 0 | 0 | 0 |
| type_erasure | go | cold | 1886728 | 1886728 | 1886728 | 0 | 0 | 0 |
| type_erasure | go | cold | 1746501 | 1643812 | 1939103 | 0 | 0 | 0 |
| type_erasure | go | cold | 1752038 | 1642273 | 1920272 | 0 | 0 | 0 |
| utilities | go | cold | 2816419 | 2816419 | 2816419 | 0 | 0 | 0 |
| utilities | go | cold | 1738130 | 1622336 | 1999251 | 0 | 0 | 0 |
| utilities | go | cold | 1707693 | 1602518 | 1875692 | 0 | 0 | 0 |
| utilities | go | cold | 1609146 | 1609146 | 1609146 | 0 | 0 | 0 |
| utilities | go | cold | 1702919 | 1606476 | 1867637 | 0 | 0 | 0 |
| utilities | go | cold | 1714325 | 1609257 | 1944563 | 0 | 0 | 0 |
| utilities | go | cold | 1730195 | 1730195 | 1730195 | 0 | 0 | 0 |
| utilities | go | cold | 1679049 | 1586398 | 1806857 | 0 | 0 | 0 |
| utilities | go | cold | 1707743 | 1598876 | 1904972 | 0 | 0 | 0 |
| utilities | go | cold | 1729470 | 1729470 | 1729470 | 0 | 0 | 0 |
| utilities | go | cold | 1727105 | 1630211 | 1872181 | 0 | 0 | 0 |
| utilities | go | cold | 1707212 | 1603716 | 1886152 | 0 | 0 | 0 |
| utilities | go | cold | 1810653 | 1810653 | 1810653 | 0 | 0 | 0 |
| utilities | go | cold | 1709341 | 1598220 | 1839388 | 0 | 0 | 0 |
| utilities | go | cold | 1709286 | 1599808 | 1879308 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 2543931 | 2543931 | 2543931 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1685832 | 1545204 | 1934429 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1615238 | 1531323 | 1748556 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1779449 | 1779449 | 1779449 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1648816 | 1526453 | 1802533 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1631022 | 1541738 | 1793697 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1673443 | 1673443 | 1673443 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1631002 | 1531649 | 1759878 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1622085 | 1535421 | 1775056 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1658109 | 1658109 | 1658109 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1665162 | 1536578 | 1815137 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1627240 | 1532771 | 1779324 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1711160 | 1711160 | 1711160 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1632962 | 1514060 | 1767146 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 1623529 | 1536173 | 1756020 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 12672241 | 12672241 | 12672241 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 11304838 | 11121352 | 11596688 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 11049595 | 11049595 | 11049595 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 11232481 | 11044855 | 11646264 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 10959027 | 10959027 | 10959027 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 11328960 | 11103617 | 11971977 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 12897609 | 12897609 | 12897609 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 11271621 | 11080253 | 11919036 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 11411617 | 11411617 | 11411617 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 11298016 | 11114808 | 11734008 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 2250279 | 2250279 | 2250279 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1693160 | 1584825 | 1852568 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1667041 | 1570698 | 1803696 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1745936 | 1745936 | 1745936 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1718995 | 1632631 | 1954592 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1681393 | 1584950 | 1970502 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1651050 | 1651050 | 1651050 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1688762 | 1587941 | 1834709 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1665278 | 1573187 | 1841909 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1597313 | 1597313 | 1597313 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1688998 | 1585923 | 1876373 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1704106 | 1595209 | 1897363 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1806356 | 1806356 | 1806356 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1659822 | 1568523 | 1799928 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 1666850 | 1583287 | 1816069 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 2361429 | 2361429 | 2361429 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1883371 | 1765057 | 2073523 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1842368 | 1750645 | 2038190 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1928743 | 1928743 | 1928743 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1865378 | 1754211 | 1980791 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1848976 | 1751291 | 2024344 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1972190 | 1972190 | 1972190 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1847204 | 1748216 | 1968163 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1854637 | 1757839 | 2017080 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1823533 | 1823533 | 1823533 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1853269 | 1752048 | 1957398 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1851225 | 1757983 | 2007994 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1785220 | 1785220 | 1785220 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1840922 | 1757652 | 1992820 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 1852417 | 1756661 | 1989708 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1850575 | 1850575 | 1850575 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1716415 | 1625757 | 1850088 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1699282 | 1603340 | 1863539 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1819946 | 1819946 | 1819946 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1686529 | 1593937 | 1790311 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1691161 | 1596106 | 1842664 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1608019 | 1608019 | 1608019 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1688236 | 1594874 | 1826254 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1694724 | 1598946 | 1867846 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1636537 | 1636537 | 1636537 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1708504 | 1610604 | 1988728 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1698195 | 1603260 | 1874521 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1683898 | 1683898 | 1683898 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1701862 | 1601320 | 1820057 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 1724194 | 1607378 | 1931137 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2562582 | 2562582 | 2562582 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2004407 | 1915940 | 2177822 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2045234 | 1945886 | 2219415 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2457007 | 2457007 | 2457007 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2088902 | 1943862 | 2365712 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2056016 | 1942389 | 2243982 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2218243 | 2218243 | 2218243 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2023052 | 1921299 | 2205734 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2034605 | 1937590 | 2204417 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2313334 | 2313334 | 2313334 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2017100 | 1944037 | 2194126 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2054347 | 1942238 | 2232640 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 1979099 | 1979099 | 1979099 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2018989 | 1929214 | 2161550 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 2028949 | 1937795 | 2178672 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 2293049 | 2293049 | 2293049 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1672511 | 1582080 | 1809491 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1677531 | 1593080 | 1845044 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1685485 | 1685485 | 1685485 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1708720 | 1594578 | 1828308 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1675583 | 1591563 | 1825948 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 2210688 | 2210688 | 2210688 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1675943 | 1593136 | 1794002 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1682831 | 1601321 | 1830827 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1741032 | 1741032 | 1741032 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1690831 | 1601090 | 1835536 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1708850 | 1603606 | 1893832 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1819064 | 1819064 | 1819064 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1690885 | 1605800 | 1894362 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 1684679 | 1591778 | 1838817 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4616898 | 4616898 | 4616898 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4020630 | 3823816 | 4506870 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4029772 | 3853438 | 4275529 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 3864269 | 3864269 | 3864269 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4177964 | 3936331 | 4550041 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4042502 | 3880219 | 4265300 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4125821 | 4125821 | 4125821 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 3968311 | 3845724 | 4231576 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4023971 | 3870285 | 4393939 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4187672 | 4187672 | 4187672 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4056092 | 3892863 | 4472213 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4056303 | 3859755 | 4364734 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 3922944 | 3922944 | 3922944 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4041204 | 3883746 | 4335930 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 4027409 | 3867264 | 4311955 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 2497659 | 2497659 | 2497659 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1677100 | 1601981 | 1809767 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1688802 | 1598355 | 1849337 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 2125992 | 2125992 | 2125992 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1698771 | 1607693 | 1840581 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1691022 | 1598501 | 1862582 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1685576 | 1685576 | 1685576 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1773237 | 1636668 | 1980802 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1698365 | 1598615 | 1861205 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1628151 | 1628151 | 1628151 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1671645 | 1594979 | 1850043 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1682460 | 1597718 | 1829094 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1634439 | 1634439 | 1634439 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1691688 | 1600029 | 1845539 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 1690866 | 1597519 | 1860819 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2564550 | 2564550 | 2564550 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2163243 | 2017056 | 2364941 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2127255 | 2019841 | 2292203 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2119836 | 2119836 | 2119836 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2123302 | 2018614 | 2240034 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2134554 | 2017837 | 2293395 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2099983 | 2099983 | 2099983 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2105628 | 1981012 | 2260738 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2133276 | 2019711 | 2324434 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2129138 | 2129138 | 2129138 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2119675 | 2043505 | 2303595 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2121073 | 2019461 | 2289347 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2178422 | 2178422 | 2178422 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2106631 | 2032414 | 2227039 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 2131933 | 2028963 | 2324254 | 0 | 0 | 0 |
| apis | node | warm | 809166 | 809166 | 809166 | 562000 | 0 | 1 |
| apis | node | warm | 525608 | 457589 | 1005294 | 504684 | 0 | 1 |
| apis | node | warm | 402695 | 357739 | 571235 | 231450 | 0 | 1 |
| apis | node | warm | 341418 | 317483 | 445877 | 179755 | 0 | 1 |
| apis | node | warm | 334395 | 319156 | 423849 | 171734 | 0 | 1 |
| apis | node | warm | 947088 | 947088 | 947088 | 648000 | 0 | 1 |
| apis | node | warm | 593567 | 447130 | 733898 | 351632 | 0 | 1 |
| apis | node | warm | 400781 | 366997 | 570433 | 238391 | 0 | 1 |
| apis | node | warm | 342901 | 318776 | 448061 | 181610 | 0 | 1 |
| apis | node | warm | 333899 | 315068 | 423234 | 172926 | 0 | 1 |
| apis | node | warm | 999884 | 999884 | 999884 | 698000 | 0 | 1 |
| apis | node | warm | 547620 | 450566 | 720769 | 342400 | 0 | 1 |
| apis | node | warm | 396944 | 357228 | 541944 | 227711 | 0 | 1 |
| apis | node | warm | 345606 | 323004 | 437300 | 177985 | 0 | 1 |
| apis | node | warm | 337030 | 317102 | 419597 | 175373 | 0 | 1 |
| apis | node | warm | 1000445 | 1000445 | 1000445 | 673000 | 0 | 1 |
| apis | node | warm | 572007 | 442230 | 750515 | 343700 | 0 | 1 |
| apis | node | warm | 407554 | 365834 | 543281 | 226274 | 0 | 1 |
| apis | node | warm | 341228 | 318855 | 436399 | 177356 | 0 | 1 |
| apis | node | warm | 338061 | 319387 | 427361 | 174594 | 0 | 1 |
| apis | node | warm | 836799 | 836799 | 836799 | 568000 | 0 | 1 |
| apis | node | warm | 627692 | 482016 | 989359 | 413450 | 0 | 1 |
| apis | node | warm | 401162 | 361306 | 556892 | 232703 | 0 | 1 |
| apis | node | warm | 344485 | 321361 | 449393 | 179012 | 0 | 1 |
| apis | node | warm | 338062 | 318314 | 423324 | 174518 | 0 | 1 |
| array_methods | node | warm | 731038 | 731038 | 731038 | 448000 | 0 | 1 |
| array_methods | node | warm | 583843 | 500075 | 815118 | 388619 | 0 | 1 |
| array_methods | node | warm | 420799 | 376846 | 598532 | 247343 | 0 | 1 |
| array_methods | node | warm | 357153 | 329175 | 465144 | 196821 | 0 | 1 |
| array_methods | node | warm | 353201 | 335107 | 440877 | 189139 | 0 | 1 |
| array_methods | node | warm | 1007474 | 1007474 | 1007474 | 643000 | 0 | 1 |
| array_methods | node | warm | 636314 | 485261 | 869026 | 374222 | 0 | 1 |
| array_methods | node | warm | 418945 | 379380 | 588312 | 246672 | 0 | 1 |
| array_methods | node | warm | 361516 | 331440 | 471595 | 200634 | 0 | 1 |
| array_methods | node | warm | 350165 | 330608 | 443502 | 191162 | 0 | 1 |
| array_methods | node | warm | 753311 | 753311 | 753311 | 462000 | 0 | 1 |
| array_methods | node | warm | 583387 | 473339 | 775808 | 364800 | 0 | 1 |
| array_methods | node | warm | 417674 | 376215 | 575918 | 245840 | 0 | 1 |
| array_methods | node | warm | 361757 | 330077 | 468149 | 197110 | 0 | 1 |
| array_methods | node | warm | 348161 | 325969 | 443603 | 191093 | 0 | 1 |
| array_methods | node | warm | 903667 | 903667 | 903667 | 553000 | 0 | 1 |
| array_methods | node | warm | 573869 | 469872 | 851467 | 364200 | 0 | 1 |
| array_methods | node | warm | 422086 | 377998 | 609403 | 250239 | 0 | 1 |
| array_methods | node | warm | 355996 | 327492 | 470844 | 196693 | 0 | 1 |
| array_methods | node | warm | 348737 | 331459 | 444795 | 190744 | 0 | 1 |
| array_methods | node | warm | 876665 | 876665 | 876665 | 575000 | 0 | 1 |
| array_methods | node | warm | 636964 | 484089 | 879816 | 382947 | 0 | 1 |
| array_methods | node | warm | 424676 | 382687 | 578308 | 259766 | 0 | 1 |
| array_methods | node | warm | 363430 | 330337 | 466776 | 197086 | 0 | 1 |
| array_methods | node | warm | 350956 | 328825 | 445476 | 190835 | 0 | 1 |
| async | node | warm | 939564 | 939564 | 939564 | 587000 | 0 | 1 |
| async | node | warm | 686399 | 463350 | 925974 | 452900 | 0 | 1 |
| async | node | warm | 456747 | 415148 | 651998 | 288494 | 0 | 1 |
| async | node | warm | 395010 | 359392 | 505070 | 232401 | 0 | 1 |
| async | node | warm | 390351 | 365183 | 490502 | 229448 | 0 | 1 |
| async | node | warm | 758566 | 758566 | 758566 | 495000 | 0 | 1 |
| async | node | warm | 711661 | 481415 | 941041 | 465200 | 0 | 1 |
| async | node | warm | 462809 | 420017 | 672547 | 303760 | 0 | 1 |
| async | node | warm | 394760 | 364623 | 514097 | 234058 | 0 | 1 |
| async | node | warm | 386505 | 363740 | 486745 | 228328 | 0 | 1 |
| async | node | warm | 954062 | 954062 | 954062 | 639000 | 0 | 1 |
| async | node | warm | 658595 | 487455 | 981715 | 467200 | 0 | 1 |
| async | node | warm | 460915 | 417613 | 658626 | 286006 | 0 | 1 |
| async | node | warm | 393988 | 364231 | 509809 | 233287 | 0 | 1 |
| async | node | warm | 387836 | 364212 | 498397 | 228773 | 0 | 1 |
| async | node | warm | 756877 | 756877 | 756877 | 492000 | 0 | 1 |
| async | node | warm | 667037 | 452910 | 866596 | 432400 | 0 | 1 |
| async | node | warm | 467177 | 418896 | 682891 | 301863 | 0 | 1 |
| async | node | warm | 393562 | 360765 | 507184 | 232503 | 0 | 1 |
| async | node | warm | 387265 | 361446 | 484149 | 225981 | 0 | 1 |
| async | node | warm | 989349 | 989349 | 989349 | 633000 | 0 | 1 |
| async | node | warm | 674090 | 475994 | 950806 | 458700 | 0 | 1 |
| async | node | warm | 454493 | 408075 | 672597 | 295336 | 0 | 1 |
| async | node | warm | 394439 | 361006 | 503106 | 234592 | 0 | 1 |
| async | node | warm | 384560 | 358752 | 486664 | 228014 | 0 | 1 |
| for_of | node | warm | 930588 | 930588 | 930588 | 562000 | 0 | 1 |
| for_of | node | warm | 629746 | 463049 | 974275 | 522263 | 0 | 1 |
| for_of | node | warm | 401963 | 366686 | 575237 | 229549 | 0 | 1 |
| for_of | node | warm | 342651 | 316191 | 448597 | 178523 | 0 | 1 |
| for_of | node | warm | 334476 | 315399 | 419066 | 171900 | 0 | 1 |
| for_of | node | warm | 941849 | 941849 | 941849 | 647000 | 0 | 1 |
| for_of | node | warm | 610390 | 467468 | 777176 | 343526 | 0 | 1 |
| for_of | node | warm | 401653 | 355525 | 573854 | 228327 | 0 | 1 |
| for_of | node | warm | 336288 | 317553 | 444434 | 174559 | 0 | 1 |
| for_of | node | warm | 331890 | 312363 | 417814 | 173452 | 0 | 1 |
| for_of | node | warm | 936669 | 936669 | 936669 | 635000 | 0 | 1 |
| for_of | node | warm | 586654 | 454243 | 738692 | 326050 | 0 | 1 |
| for_of | node | warm | 406061 | 360890 | 567142 | 228649 | 0 | 1 |
| for_of | node | warm | 338047 | 317623 | 441027 | 175810 | 0 | 1 |
| for_of | node | warm | 329295 | 311652 | 415359 | 171447 | 0 | 1 |
| for_of | node | warm | 906391 | 906391 | 906391 | 573000 | 0 | 1 |
| for_of | node | warm | 637300 | 463630 | 912904 | 529000 | 0 | 1 |
| for_of | node | warm | 403977 | 362339 | 545045 | 230312 | 0 | 1 |
| for_of | node | warm | 343703 | 314327 | 437341 | 178719 | 0 | 1 |
| for_of | node | warm | 335593 | 313070 | 416882 | 171203 | 0 | 1 |
| for_of | node | warm | 921891 | 921891 | 921891 | 553000 | 0 | 1 |
| for_of | node | warm | 533253 | 443552 | 920238 | 517350 | 0 | 1 |
| for_of | node | warm | 397024 | 358581 | 548471 | 233970 | 0 | 1 |
| for_of | node | warm | 337802 | 315749 | 437130 | 174788 | 0 | 1 |
| for_of | node | warm | 336469 | 313255 | 423403 | 173333 | 0 | 1 |
| generics | node | warm | 954061 | 954061 | 954061 | 631000 | 0 | 1 |
| generics | node | warm | 521781 | 425218 | 825878 | 324100 | 0 | 1 |
| generics | node | warm | 386669 | 350906 | 539965 | 214795 | 0 | 1 |
| generics | node | warm | 328439 | 306492 | 420238 | 168819 | 0 | 1 |
| generics | node | warm | 323544 | 306322 | 405755 | 163332 | 0 | 1 |
| generics | node | warm | 810129 | 810129 | 810129 | 537000 | 0 | 1 |
| generics | node | warm | 544054 | 428694 | 745691 | 324850 | 0 | 1 |
| generics | node | warm | 384109 | 347139 | 519506 | 208393 | 0 | 1 |
| generics | node | warm | 325539 | 307544 | 414738 | 166759 | 0 | 1 |
| generics | node | warm | 325017 | 306928 | 406291 | 163778 | 0 | 1 |
| generics | node | warm | 876565 | 876565 | 876565 | 548000 | 0 | 1 |
| generics | node | warm | 551397 | 421891 | 748877 | 311526 | 0 | 1 |
| generics | node | warm | 385513 | 348662 | 525232 | 211957 | 0 | 1 |
| generics | node | warm | 329075 | 306553 | 422132 | 167368 | 0 | 1 |
| generics | node | warm | 323514 | 306442 | 408416 | 162241 | 0 | 1 |
| generics | node | warm | 851472 | 851472 | 851472 | 506000 | 0 | 1 |
| generics | node | warm | 554624 | 427001 | 763630 | 312474 | 0 | 1 |
| generics | node | warm | 387115 | 345045 | 524085 | 211161 | 0 | 1 |
| generics | node | warm | 331039 | 307429 | 427195 | 168058 | 0 | 1 |
| generics | node | warm | 322292 | 304759 | 401442 | 164440 | 0 | 1 |
| generics | node | warm | 880813 | 880813 | 880813 | 573000 | 0 | 1 |
| generics | node | warm | 542716 | 428213 | 721490 | 315632 | 0 | 1 |
| generics | node | warm | 389449 | 347190 | 534475 | 211875 | 0 | 1 |
| generics | node | warm | 325819 | 304368 | 423124 | 165640 | 0 | 1 |
| generics | node | warm | 321361 | 304247 | 404869 | 162538 | 0 | 1 |
| microtasks | node | warm | 897233 | 897233 | 897233 | 546000 | 0 | 1 |
| microtasks | node | warm | 556638 | 420027 | 733118 | 310474 | 0 | 1 |
| microtasks | node | warm | 378138 | 338142 | 504609 | 204667 | 0 | 1 |
| microtasks | node | warm | 320759 | 302063 | 417347 | 158366 | 0 | 1 |
| microtasks | node | warm | 316712 | 297154 | 394419 | 153877 | 0 | 1 |
| microtasks | node | warm | 734645 | 734645 | 734645 | 469000 | 0 | 1 |
| microtasks | node | warm | 537541 | 404929 | 842435 | 311789 | 0 | 1 |
| microtasks | node | warm | 384511 | 336169 | 506983 | 205494 | 0 | 1 |
| microtasks | node | warm | 315640 | 296463 | 409057 | 158444 | 0 | 1 |
| microtasks | node | warm | 312433 | 295421 | 394980 | 155262 | 0 | 1 |
| microtasks | node | warm | 722833 | 722833 | 722833 | 460000 | 0 | 1 |
| microtasks | node | warm | 541028 | 415680 | 732506 | 312524 | 0 | 1 |
| microtasks | node | warm | 375223 | 340978 | 521009 | 203355 | 0 | 1 |
| microtasks | node | warm | 318925 | 298337 | 412894 | 158710 | 0 | 1 |
| microtasks | node | warm | 313105 | 296794 | 393006 | 152827 | 0 | 1 |
| microtasks | node | warm | 713796 | 713796 | 713796 | 468000 | 0 | 1 |
| microtasks | node | warm | 516070 | 404418 | 718615 | 314650 | 0 | 1 |
| microtasks | node | warm | 377180 | 339711 | 511566 | 200908 | 0 | 1 |
| microtasks | node | warm | 316571 | 295391 | 403847 | 159067 | 0 | 1 |
| microtasks | node | warm | 312073 | 295000 | 393653 | 154088 | 0 | 1 |
| microtasks | node | warm | 792695 | 792695 | 792695 | 555000 | 0 | 1 |
| microtasks | node | warm | 478809 | 385852 | 682291 | 290850 | 0 | 1 |
| microtasks | node | warm | 382687 | 338062 | 517283 | 205739 | 0 | 1 |
| microtasks | node | warm | 322422 | 300190 | 411782 | 158871 | 0 | 1 |
| microtasks | node | warm | 315970 | 299168 | 397003 | 154548 | 0 | 1 |
| modules | node | warm | 1442309 | 1442309 | 1442309 | 1132000 | 0 | 2 |
| modules | node | warm | 976946 | 695090 | 1587925 | 928526 | 0 | 2 |
| modules | node | warm | 647900 | 580993 | 890562 | 497568 | 0 | 2 |
| modules | node | warm | 562989 | 511481 | 762458 | 408633 | 0 | 2 |
| modules | node | warm | 543362 | 498276 | 731709 | 397921 | 0 | 2 |
| modules | node | warm | 1618294 | 1618294 | 1618294 | 1310000 | 0 | 2 |
| modules | node | warm | 978549 | 665223 | 1335697 | 721579 | 0 | 2 |
| modules | node | warm | 653260 | 577988 | 940921 | 490441 | 0 | 2 |
| modules | node | warm | 559293 | 503556 | 751216 | 406552 | 0 | 2 |
| modules | node | warm | 551157 | 508766 | 735347 | 398976 | 0 | 2 |
| modules | node | warm | 1260744 | 1260744 | 1260744 | 989000 | 0 | 2 |
| modules | node | warm | 927622 | 693267 | 1190601 | 721211 | 0 | 2 |
| modules | node | warm | 647750 | 572367 | 906542 | 491853 | 0 | 2 |
| modules | node | warm | 562187 | 510189 | 763290 | 407592 | 0 | 2 |
| modules | node | warm | 554062 | 508005 | 737811 | 400923 | 0 | 2 |
| modules | node | warm | 1454423 | 1454423 | 1454423 | 1137000 | 0 | 2 |
| modules | node | warm | 989580 | 674521 | 1282306 | 720632 | 0 | 2 |
| modules | node | warm | 645275 | 572969 | 922312 | 489202 | 0 | 2 |
| modules | node | warm | 554192 | 510019 | 770704 | 405934 | 0 | 2 |
| modules | node | warm | 546568 | 505039 | 735717 | 398624 | 0 | 2 |
| modules | node | warm | 1380803 | 1380803 | 1380803 | 1119000 | 0 | 2 |
| modules | node | warm | 1033813 | 695681 | 1448892 | 784350 | 0 | 2 |
| modules | node | warm | 657288 | 578819 | 911481 | 499522 | 0 | 2 |
| modules | node | warm | 563640 | 508696 | 759006 | 411254 | 0 | 2 |
| modules | node | warm | 551628 | 510820 | 731479 | 397191 | 0 | 2 |
| ops | node | warm | 830422 | 830422 | 830422 | 544000 | 0 | 1 |
| ops | node | warm | 546898 | 451863 | 744169 | 336900 | 0 | 1 |
| ops | node | warm | 397004 | 356086 | 535106 | 220280 | 0 | 1 |
| ops | node | warm | 335347 | 311292 | 432471 | 175284 | 0 | 1 |
| ops | node | warm | 333453 | 316090 | 417213 | 170622 | 0 | 1 |
| ops | node | warm | 784445 | 784445 | 784445 | 460000 | 0 | 1 |
| ops | node | warm | 606311 | 451477 | 719807 | 339947 | 0 | 1 |
| ops | node | warm | 394589 | 356607 | 556988 | 226927 | 0 | 1 |
| ops | node | warm | 339950 | 317954 | 436700 | 174374 | 0 | 1 |
| ops | node | warm | 332251 | 312523 | 416651 | 172211 | 0 | 1 |
| ops | node | warm | 804769 | 804769 | 804769 | 504000 | 0 | 1 |
| ops | node | warm | 570834 | 439975 | 748421 | 331450 | 0 | 1 |
| ops | node | warm | 393433 | 354864 | 550064 | 217976 | 0 | 1 |
| ops | node | warm | 337797 | 313175 | 439681 | 176967 | 0 | 1 |
| ops | node | warm | 332812 | 316281 | 417813 | 171500 | 0 | 1 |
| ops | node | warm | 814296 | 814296 | 814296 | 549000 | 0 | 1 |
| ops | node | warm | 555505 | 440306 | 738578 | 340810 | 0 | 1 |
| ops | node | warm | 398262 | 358240 | 549283 | 226410 | 0 | 1 |
| ops | node | warm | 337000 | 315640 | 440101 | 176692 | 0 | 1 |
| ops | node | warm | 329816 | 314046 | 410480 | 169522 | 0 | 1 |
| ops | node | warm | 793713 | 793713 | 793713 | 530000 | 0 | 1 |
| ops | node | warm | 549263 | 439074 | 727287 | 331700 | 0 | 1 |
| ops | node | warm | 405891 | 366516 | 539921 | 224218 | 0 | 1 |
| ops | node | warm | 337661 | 316130 | 435647 | 175988 | 0 | 1 |
| ops | node | warm | 332010 | 315619 | 408681 | 169161 | 0 | 1 |
| promises | node | warm | 886253 | 886253 | 886253 | 554000 | 0 | 1 |
| promises | node | warm | 496758 | 419868 | 767432 | 310550 | 0 | 1 |
| promises | node | warm | 377547 | 339404 | 519351 | 200683 | 0 | 1 |
| promises | node | warm | 342751 | 302334 | 439555 | 170442 | 0 | 1 |
| promises | node | warm | 316020 | 298917 | 402243 | 158444 | 0 | 1 |
| promises | node | warm | 845717 | 845717 | 845717 | 564000 | 0 | 1 |
| promises | node | warm | 525985 | 391083 | 872798 | 492667 | 0 | 1 |
| promises | node | warm | 379160 | 340076 | 521826 | 207156 | 0 | 1 |
| promises | node | warm | 323725 | 304639 | 426921 | 160193 | 0 | 1 |
| promises | node | warm | 316150 | 297405 | 395521 | 155574 | 0 | 1 |
| promises | node | warm | 749694 | 749694 | 749694 | 475000 | 0 | 1 |
| promises | node | warm | 542401 | 422673 | 812333 | 311650 | 0 | 1 |
| promises | node | warm | 395305 | 336119 | 539394 | 211915 | 0 | 1 |
| promises | node | warm | 325398 | 303105 | 418685 | 162088 | 0 | 1 |
| promises | node | warm | 314377 | 296663 | 396699 | 156314 | 0 | 1 |
| promises | node | warm | 769121 | 769121 | 769121 | 490000 | 0 | 1 |
| promises | node | warm | 525773 | 416460 | 804397 | 301842 | 0 | 1 |
| promises | node | warm | 378809 | 338383 | 534515 | 205627 | 0 | 1 |
| promises | node | warm | 320689 | 300852 | 412938 | 162272 | 0 | 1 |
| promises | node | warm | 315208 | 299749 | 398076 | 156731 | 0 | 1 |
| promises | node | warm | 809388 | 809388 | 809388 | 505000 | 0 | 1 |
| promises | node | warm | 508055 | 396944 | 724150 | 303600 | 0 | 1 |
| promises | node | warm | 379501 | 338794 | 532321 | 205800 | 0 | 1 |
| promises | node | warm | 326871 | 305871 | 423454 | 162216 | 0 | 1 |
| promises | node | warm | 318305 | 298898 | 396744 | 156793 | 0 | 1 |
| string_methods | node | warm | 847549 | 847549 | 847549 | 564000 | 0 | 1 |
| string_methods | node | warm | 589980 | 462138 | 978393 | 370105 | 0 | 1 |
| string_methods | node | warm | 404649 | 368620 | 573218 | 240470 | 0 | 1 |
| string_methods | node | warm | 358376 | 328444 | 465869 | 195084 | 0 | 1 |
| string_methods | node | warm | 345597 | 323825 | 442951 | 186418 | 0 | 1 |
| string_methods | node | warm | 1015649 | 1015649 | 1015649 | 637000 | 0 | 1 |
| string_methods | node | warm | 599573 | 467497 | 808906 | 379667 | 0 | 1 |
| string_methods | node | warm | 422523 | 379045 | 618003 | 247965 | 0 | 1 |
| string_methods | node | warm | 366797 | 330848 | 471846 | 198134 | 0 | 1 |
| string_methods | node | warm | 350455 | 329696 | 441689 | 189340 | 0 | 1 |
| string_methods | node | warm | 797294 | 797294 | 797294 | 491000 | 0 | 1 |
| string_methods | node | warm | 572262 | 481865 | 778979 | 360550 | 0 | 1 |
| string_methods | node | warm | 414653 | 371025 | 578719 | 240128 | 0 | 1 |
| string_methods | node | warm | 357670 | 329706 | 458080 | 192503 | 0 | 1 |
| string_methods | node | warm | 346688 | 328013 | 443562 | 188071 | 0 | 1 |
| string_methods | node | warm | 899047 | 899047 | 899047 | 562000 | 0 | 1 |
| string_methods | node | warm | 583002 | 462138 | 871650 | 372000 | 0 | 1 |
| string_methods | node | warm | 418570 | 376225 | 607924 | 246484 | 0 | 1 |
| string_methods | node | warm | 361616 | 330417 | 464332 | 192653 | 0 | 1 |
| string_methods | node | warm | 347710 | 329145 | 440878 | 189013 | 0 | 1 |
| string_methods | node | warm | 977953 | 977953 | 977953 | 567000 | 0 | 1 |
| string_methods | node | warm | 567278 | 466286 | 756436 | 355850 | 0 | 1 |
| string_methods | node | warm | 409066 | 372698 | 585156 | 235880 | 0 | 1 |
| string_methods | node | warm | 361487 | 331279 | 465178 | 195053 | 0 | 1 |
| string_methods | node | warm | 344364 | 324887 | 434786 | 185748 | 0 | 1 |
| switch | node | warm | 814787 | 814787 | 814787 | 543000 | 0 | 1 |
| switch | node | warm | 551683 | 420229 | 871445 | 317105 | 0 | 1 |
| switch | node | warm | 389404 | 338513 | 511281 | 203682 | 0 | 1 |
| switch | node | warm | 321991 | 301693 | 421460 | 160094 | 0 | 1 |
| switch | node | warm | 314067 | 296564 | 400150 | 154837 | 0 | 1 |
| switch | node | warm | 783072 | 783072 | 783072 | 501000 | 0 | 1 |
| switch | node | warm | 514837 | 407904 | 746633 | 307100 | 0 | 1 |
| switch | node | warm | 374637 | 343402 | 506041 | 202127 | 0 | 1 |
| switch | node | warm | 320598 | 299058 | 410520 | 160513 | 0 | 1 |
| switch | node | warm | 313194 | 296343 | 392155 | 153570 | 0 | 1 |
| switch | node | warm | 791177 | 791177 | 791177 | 499000 | 0 | 1 |
| switch | node | warm | 531700 | 427271 | 752945 | 305619 | 0 | 1 |
| switch | node | warm | 374982 | 336670 | 526158 | 204937 | 0 | 1 |
| switch | node | warm | 321020 | 301513 | 413410 | 159396 | 0 | 1 |
| switch | node | warm | 313485 | 296473 | 395972 | 154537 | 0 | 1 |
| switch | node | warm | 929670 | 929670 | 929670 | 589000 | 0 | 1 |
| switch | node | warm | 489429 | 389479 | 749413 | 458400 | 0 | 1 |
| switch | node | warm | 377682 | 340607 | 510023 | 203221 | 0 | 1 |
| switch | node | warm | 316701 | 296573 | 413896 | 159938 | 0 | 1 |
| switch | node | warm | 316090 | 297695 | 397531 | 153638 | 0 | 1 |
| switch | node | warm | 889124 | 889124 | 889124 | 560000 | 0 | 1 |
| switch | node | warm | 511797 | 421811 | 760615 | 308895 | 0 | 1 |
| switch | node | warm | 385527 | 341699 | 508796 | 207047 | 0 | 1 |
| switch | node | warm | 324776 | 302555 | 416461 | 158349 | 0 | 1 |
| switch | node | warm | 315569 | 299829 | 408356 | 155237 | 0 | 1 |
| throws | node | warm | 663540 | 663540 | 663540 | 392000 | 0 | 1 |
| throws | node | warm | 526740 | 414501 | 690762 | 286263 | 0 | 1 |
| throws | node | warm | 376826 | 344323 | 504859 | 191277 | 0 | 1 |
| throws | node | warm | 321030 | 298467 | 410660 | 153761 | 0 | 1 |
| throws | node | warm | 313425 | 298097 | 391859 | 146846 | 0 | 1 |
| throws | node | warm | 669181 | 669181 | 669181 | 376000 | 0 | 1 |
| throws | node | warm | 466927 | 390262 | 700230 | 276550 | 0 | 1 |
| throws | node | warm | 367779 | 336739 | 497004 | 187164 | 0 | 1 |
| throws | node | warm | 320759 | 301091 | 401472 | 155465 | 0 | 1 |
| throws | node | warm | 312834 | 296643 | 389249 | 145119 | 0 | 1 |
| throws | node | warm | 808159 | 808159 | 808159 | 432000 | 0 | 1 |
| throws | node | warm | 480432 | 408335 | 667302 | 273048 | 0 | 1 |
| throws | node | warm | 366496 | 335587 | 480888 | 186465 | 0 | 1 |
| throws | node | warm | 321981 | 303887 | 404117 | 150080 | 0 | 1 |
| throws | node | warm | 313977 | 298647 | 394750 | 148433 | 0 | 1 |
| throws | node | warm | 670183 | 670183 | 670183 | 382000 | 0 | 1 |
| throws | node | warm | 516281 | 392725 | 706792 | 281789 | 0 | 1 |
| throws | node | warm | 376927 | 343302 | 491137 | 191003 | 0 | 1 |
| throws | node | warm | 321896 | 301252 | 403877 | 152138 | 0 | 1 |
| throws | node | warm | 317553 | 301342 | 390932 | 147234 | 0 | 1 |
| throws | node | warm | 835021 | 835021 | 835021 | 503000 | 0 | 1 |
| throws | node | warm | 497595 | 388929 | 655089 | 274900 | 0 | 1 |
| throws | node | warm | 376826 | 342671 | 492064 | 188613 | 0 | 1 |
| throws | node | warm | 323400 | 301433 | 409217 | 151574 | 0 | 1 |
| throws | node | warm | 315520 | 296814 | 386554 | 147027 | 0 | 1 |
| try_catch | node | warm | 910639 | 910639 | 910639 | 497000 | 0 | 1 |
| try_catch | node | warm | 638898 | 475123 | 881033 | 404800 | 0 | 1 |
| try_catch | node | warm | 414337 | 379851 | 606381 | 244472 | 0 | 1 |
| try_catch | node | warm | 358090 | 327612 | 469462 | 195369 | 0 | 1 |
| try_catch | node | warm | 344454 | 325248 | 437211 | 184667 | 0 | 1 |
| try_catch | node | warm | 894188 | 894188 | 894188 | 559000 | 0 | 1 |
| try_catch | node | warm | 643402 | 497023 | 908285 | 398316 | 0 | 1 |
| try_catch | node | warm | 421275 | 374731 | 594008 | 244768 | 0 | 1 |
| try_catch | node | warm | 357920 | 329385 | 474632 | 194158 | 0 | 1 |
| try_catch | node | warm | 343032 | 326219 | 433028 | 181068 | 0 | 1 |
| try_catch | node | warm | 733734 | 733734 | 733734 | 447000 | 0 | 1 |
| try_catch | node | warm | 655259 | 516400 | 869110 | 428850 | 0 | 1 |
| try_catch | node | warm | 429691 | 377096 | 610755 | 248598 | 0 | 1 |
| try_catch | node | warm | 357018 | 329335 | 459913 | 190278 | 0 | 1 |
| try_catch | node | warm | 343317 | 322893 | 432927 | 182137 | 0 | 1 |
| try_catch | node | warm | 1006191 | 1006191 | 1006191 | 599000 | 0 | 1 |
| try_catch | node | warm | 602314 | 484550 | 849994 | 374611 | 0 | 1 |
| try_catch | node | warm | 414392 | 376144 | 593827 | 244758 | 0 | 1 |
| try_catch | node | warm | 353922 | 325037 | 453707 | 191391 | 0 | 1 |
| try_catch | node | warm | 345821 | 325558 | 443793 | 184194 | 0 | 1 |
| try_catch | node | warm | 806963 | 806963 | 806963 | 489000 | 0 | 1 |
| try_catch | node | warm | 619386 | 486454 | 867111 | 371789 | 0 | 1 |
| try_catch | node | warm | 412123 | 373970 | 601888 | 239138 | 0 | 1 |
| try_catch | node | warm | 357909 | 327943 | 462888 | 190441 | 0 | 1 |
| try_catch | node | warm | 346758 | 324136 | 434746 | 184689 | 0 | 1 |
| type_erasure | node | warm | 812267 | 812267 | 812267 | 516000 | 0 | 1 |
| type_erasure | node | warm | 561837 | 422813 | 897074 | 331842 | 0 | 1 |
| type_erasure | node | warm | 384630 | 350546 | 526836 | 211401 | 0 | 1 |
| type_erasure | node | warm | 328974 | 308225 | 421235 | 167800 | 0 | 1 |
| type_erasure | node | warm | 324035 | 305189 | 411091 | 164769 | 0 | 1 |
| type_erasure | node | warm | 949659 | 949659 | 949659 | 661000 | 0 | 1 |
| type_erasure | node | warm | 525247 | 409388 | 733313 | 323737 | 0 | 1 |
| type_erasure | node | warm | 394990 | 349564 | 545025 | 214695 | 0 | 1 |
| type_erasure | node | warm | 331850 | 310810 | 426986 | 168086 | 0 | 1 |
| type_erasure | node | warm | 324907 | 306763 | 410890 | 162473 | 0 | 1 |
| type_erasure | node | warm | 814096 | 814096 | 814096 | 540000 | 0 | 1 |
| type_erasure | node | warm | 552279 | 430418 | 785186 | 320632 | 0 | 1 |
| type_erasure | node | warm | 403636 | 354663 | 546107 | 227727 | 0 | 1 |
| type_erasure | node | warm | 330558 | 307474 | 422126 | 169465 | 0 | 1 |
| type_erasure | node | warm | 325738 | 307905 | 411231 | 163999 | 0 | 1 |
| type_erasure | node | warm | 753096 | 753096 | 753096 | 480000 | 0 | 1 |
| type_erasure | node | warm | 539284 | 425999 | 760559 | 326000 | 0 | 1 |
| type_erasure | node | warm | 396613 | 348432 | 519918 | 217968 | 0 | 1 |
| type_erasure | node | warm | 329536 | 307043 | 430387 | 166660 | 0 | 1 |
| type_erasure | node | warm | 321681 | 304558 | 406697 | 165429 | 0 | 1 |
| type_erasure | node | warm | 862834 | 862834 | 862834 | 507000 | 0 | 1 |
| type_erasure | node | warm | 541909 | 417964 | 732486 | 310000 | 0 | 1 |
| type_erasure | node | warm | 388377 | 356222 | 546674 | 218270 | 0 | 1 |
| type_erasure | node | warm | 332521 | 310159 | 427983 | 167023 | 0 | 1 |
| type_erasure | node | warm | 324611 | 308756 | 408216 | 163092 | 0 | 1 |
| utilities | node | warm | 919797 | 919797 | 919797 | 634000 | 0 | 1 |
| utilities | node | warm | 561045 | 463911 | 923830 | 374000 | 0 | 1 |
| utilities | node | warm | 421500 | 373590 | 554093 | 241298 | 0 | 1 |
| utilities | node | warm | 357930 | 328534 | 457309 | 197164 | 0 | 1 |
| utilities | node | warm | 349003 | 328173 | 433374 | 190931 | 0 | 1 |
| utilities | node | warm | 988583 | 988583 | 988583 | 633000 | 0 | 1 |
| utilities | node | warm | 623594 | 463200 | 829155 | 353158 | 0 | 1 |
| utilities | node | warm | 413154 | 371224 | 599783 | 259421 | 0 | 1 |
| utilities | node | warm | 354723 | 328283 | 454202 | 199428 | 0 | 1 |
| utilities | node | warm | 351287 | 328624 | 435077 | 192440 | 0 | 1 |
| utilities | node | warm | 760454 | 760454 | 760454 | 502000 | 0 | 1 |
| utilities | node | warm | 531138 | 457579 | 741838 | 343850 | 0 | 1 |
| utilities | node | warm | 415178 | 373710 | 575568 | 249868 | 0 | 1 |
| utilities | node | warm | 356136 | 329315 | 456607 | 195230 | 0 | 1 |
| utilities | node | warm | 349944 | 328093 | 433413 | 191952 | 0 | 1 |
| utilities | node | warm | 1023800 | 1023800 | 1023800 | 665000 | 0 | 1 |
| utilities | node | warm | 538518 | 455394 | 823825 | 350050 | 0 | 1 |
| utilities | node | warm | 415710 | 376565 | 584434 | 245113 | 0 | 1 |
| utilities | node | warm | 360365 | 328874 | 460174 | 196106 | 0 | 1 |
| utilities | node | warm | 352760 | 327803 | 443898 | 192246 | 0 | 1 |
| utilities | node | warm | 806457 | 806457 | 806457 | 523000 | 0 | 1 |
| utilities | node | warm | 612964 | 474421 | 812498 | 363684 | 0 | 1 |
| utilities | node | warm | 414347 | 374351 | 569401 | 244947 | 0 | 1 |
| utilities | node | warm | 358361 | 332031 | 458832 | 196839 | 0 | 1 |
| utilities | node | warm | 348291 | 324606 | 435627 | 190936 | 0 | 1 |
| apis | go | warm | 1815147 | 1815147 | 1815147 | 0 | 0 | 0 |
| apis | go | warm | 1768869 | 1663308 | 1905884 | 0 | 0 | 0 |
| apis | go | warm | 1799307 | 1671699 | 1981984 | 0 | 0 | 0 |
| apis | go | warm | 2089382 | 2089382 | 2089382 | 0 | 0 | 0 |
| apis | go | warm | 1877580 | 1738712 | 2116655 | 0 | 0 | 0 |
| apis | go | warm | 1778633 | 1663063 | 1963087 | 0 | 0 | 0 |
| apis | go | warm | 2024295 | 2024295 | 2024295 | 0 | 0 | 0 |
| apis | go | warm | 1755729 | 1664857 | 1899077 | 0 | 0 | 0 |
| apis | go | warm | 1782254 | 1676354 | 1976824 | 0 | 0 | 0 |
| apis | go | warm | 1919174 | 1919174 | 1919174 | 0 | 0 | 0 |
| apis | go | warm | 1748109 | 1647148 | 1939548 | 0 | 0 | 0 |
| apis | go | warm | 1787310 | 1670522 | 1973819 | 0 | 0 | 0 |
| apis | go | warm | 1734087 | 1734087 | 1734087 | 0 | 0 | 0 |
| apis | go | warm | 1793175 | 1679784 | 2044423 | 0 | 0 | 0 |
| apis | go | warm | 1792695 | 1681649 | 1951411 | 0 | 0 | 0 |
| array_methods | go | warm | 2192153 | 2192153 | 2192153 | 0 | 0 | 0 |
| array_methods | go | warm | 1869620 | 1766113 | 2062517 | 0 | 0 | 0 |
| array_methods | go | warm | 1857643 | 1736237 | 2049808 | 0 | 0 | 0 |
| array_methods | go | warm | 1846577 | 1846577 | 1846577 | 0 | 0 | 0 |
| array_methods | go | warm | 1831137 | 1739614 | 2087790 | 0 | 0 | 0 |
| array_methods | go | warm | 1861495 | 1747348 | 2072140 | 0 | 0 | 0 |
| array_methods | go | warm | 1869536 | 1869536 | 1869536 | 0 | 0 | 0 |
| array_methods | go | warm | 1859010 | 1726844 | 2113433 | 0 | 0 | 0 |
| array_methods | go | warm | 1847554 | 1737159 | 2038036 | 0 | 0 | 0 |
| array_methods | go | warm | 1810398 | 1810398 | 1810398 | 0 | 0 | 0 |
| array_methods | go | warm | 1847989 | 1751447 | 1981082 | 0 | 0 | 0 |
| array_methods | go | warm | 1865142 | 1739123 | 2055429 | 0 | 0 | 0 |
| array_methods | go | warm | 1807653 | 1807653 | 1807653 | 0 | 0 | 0 |
| array_methods | go | warm | 1870352 | 1745870 | 2073267 | 0 | 0 | 0 |
| array_methods | go | warm | 1871018 | 1751090 | 2096096 | 0 | 0 | 0 |
| async | go | warm | 2383612 | 2383612 | 2383612 | 0 | 0 | 0 |
| async | go | warm | 2142088 | 2015116 | 2413834 | 0 | 0 | 0 |
| async | go | warm | 2123668 | 1983692 | 2370587 | 0 | 0 | 0 |
| async | go | warm | 2438185 | 2438185 | 2438185 | 0 | 0 | 0 |
| async | go | warm | 2089463 | 1944774 | 2316760 | 0 | 0 | 0 |
| async | go | warm | 2112477 | 1980647 | 2347168 | 0 | 0 | 0 |
| async | go | warm | 2189423 | 2189423 | 2189423 | 0 | 0 | 0 |
| async | go | warm | 2153329 | 1978227 | 2415026 | 0 | 0 | 0 |
| async | go | warm | 2097733 | 1958985 | 2323362 | 0 | 0 | 0 |
| async | go | warm | 1934308 | 1934308 | 1934308 | 0 | 0 | 0 |
| async | go | warm | 2071940 | 1970291 | 2295434 | 0 | 0 | 0 |
| async | go | warm | 2091467 | 1956791 | 2289398 | 0 | 0 | 0 |
| async | go | warm | 2118694 | 2118694 | 2118694 | 0 | 0 | 0 |
| async | go | warm | 2073007 | 1936772 | 2283076 | 0 | 0 | 0 |
| async | go | warm | 2113033 | 1957588 | 2337690 | 0 | 0 | 0 |
| for_of | go | warm | 2060989 | 2060989 | 2060989 | 0 | 0 | 0 |
| for_of | go | warm | 1870893 | 1772846 | 2013975 | 0 | 0 | 0 |
| for_of | go | warm | 1893566 | 1776700 | 2114486 | 0 | 0 | 0 |
| for_of | go | warm | 1952828 | 1952828 | 1952828 | 0 | 0 | 0 |
| for_of | go | warm | 1897664 | 1778712 | 2091362 | 0 | 0 | 0 |
| for_of | go | warm | 1897042 | 1785421 | 2092544 | 0 | 0 | 0 |
| for_of | go | warm | 1814506 | 1814506 | 1814506 | 0 | 0 | 0 |
| for_of | go | warm | 1922877 | 1796687 | 2130266 | 0 | 0 | 0 |
| for_of | go | warm | 1894313 | 1778411 | 2102282 | 0 | 0 | 0 |
| for_of | go | warm | 1883909 | 1883909 | 1883909 | 0 | 0 | 0 |
| for_of | go | warm | 1882335 | 1761836 | 2106466 | 0 | 0 | 0 |
| for_of | go | warm | 1877857 | 1767487 | 2088942 | 0 | 0 | 0 |
| for_of | go | warm | 1883933 | 1883933 | 1883933 | 0 | 0 | 0 |
| for_of | go | warm | 1883897 | 1780867 | 2071374 | 0 | 0 | 0 |
| for_of | go | warm | 1890751 | 1767256 | 2101430 | 0 | 0 | 0 |
| generics | go | warm | 1937729 | 1937729 | 1937729 | 0 | 0 | 0 |
| generics | go | warm | 1755274 | 1623584 | 1947629 | 0 | 0 | 0 |
| generics | go | warm | 1723348 | 1634064 | 1899307 | 0 | 0 | 0 |
| generics | go | warm | 1702193 | 1702193 | 1702193 | 0 | 0 | 0 |
| generics | go | warm | 1708134 | 1627932 | 1864465 | 0 | 0 | 0 |
| generics | go | warm | 1728873 | 1633242 | 1880386 | 0 | 0 | 0 |
| generics | go | warm | 1813334 | 1813334 | 1813334 | 0 | 0 | 0 |
| generics | go | warm | 1741854 | 1646377 | 1903841 | 0 | 0 | 0 |
| generics | go | warm | 1719019 | 1628663 | 1870367 | 0 | 0 | 0 |
| generics | go | warm | 1687239 | 1687239 | 1687239 | 0 | 0 | 0 |
| generics | go | warm | 1755093 | 1639369 | 2010823 | 0 | 0 | 0 |
| generics | go | warm | 1725728 | 1635375 | 1899518 | 0 | 0 | 0 |
| generics | go | warm | 1694869 | 1694869 | 1694869 | 0 | 0 | 0 |
| generics | go | warm | 1716350 | 1639689 | 1851290 | 0 | 0 | 0 |
| generics | go | warm | 1753805 | 1643922 | 1940345 | 0 | 0 | 0 |
| microtasks | go | warm | 2157202 | 2157202 | 2157202 | 0 | 0 | 0 |
| microtasks | go | warm | 1704567 | 1597709 | 1843185 | 0 | 0 | 0 |
| microtasks | go | warm | 1702479 | 1607913 | 1841808 | 0 | 0 | 0 |
| microtasks | go | warm | 2337719 | 2337719 | 2337719 | 0 | 0 | 0 |
| microtasks | go | warm | 1726709 | 1618093 | 1884344 | 0 | 0 | 0 |
| microtasks | go | warm | 1718920 | 1615098 | 1879655 | 0 | 0 | 0 |
| microtasks | go | warm | 2100039 | 2100039 | 2100039 | 0 | 0 | 0 |
| microtasks | go | warm | 1680201 | 1590831 | 1839108 | 0 | 0 | 0 |
| microtasks | go | warm | 1711590 | 1608975 | 1883136 | 0 | 0 | 0 |
| microtasks | go | warm | 1871018 | 1871018 | 1871018 | 0 | 0 | 0 |
| microtasks | go | warm | 1659738 | 1571810 | 1802263 | 0 | 0 | 0 |
| microtasks | go | warm | 1691859 | 1596587 | 1854077 | 0 | 0 | 0 |
| microtasks | go | warm | 1682054 | 1682054 | 1682054 | 0 | 0 | 0 |
| microtasks | go | warm | 1697754 | 1602173 | 1818203 | 0 | 0 | 0 |
| microtasks | go | warm | 1705704 | 1606426 | 1882234 | 0 | 0 | 0 |
| modules | go | warm | 1752413 | 1752413 | 1752413 | 0 | 0 | 0 |
| modules | go | warm | 1721809 | 1560753 | 2025897 | 0 | 0 | 0 |
| modules | go | warm | 1666104 | 1574391 | 1818740 | 0 | 0 | 0 |
| modules | go | warm | 1701051 | 1701051 | 1701051 | 0 | 0 | 0 |
| modules | go | warm | 1682300 | 1576304 | 1828994 | 0 | 0 | 0 |
| modules | go | warm | 1671154 | 1579279 | 1834539 | 0 | 0 | 0 |
| modules | go | warm | 1903450 | 1903450 | 1903450 | 0 | 0 | 0 |
| modules | go | warm | 1668870 | 1578673 | 1795691 | 0 | 0 | 0 |
| modules | go | warm | 1679725 | 1580811 | 1817251 | 0 | 0 | 0 |
| modules | go | warm | 1714281 | 1714281 | 1714281 | 0 | 0 | 0 |
| modules | go | warm | 1685380 | 1598882 | 1812482 | 0 | 0 | 0 |
| modules | go | warm | 1679911 | 1587510 | 1843475 | 0 | 0 | 0 |
| modules | go | warm | 1685791 | 1685791 | 1685791 | 0 | 0 | 0 |
| modules | go | warm | 1715483 | 1626248 | 1865623 | 0 | 0 | 0 |
| modules | go | warm | 1672622 | 1579460 | 1808600 | 0 | 0 | 0 |
| ops | go | warm | 1838477 | 1838477 | 1838477 | 0 | 0 | 0 |
| ops | go | warm | 1749357 | 1632881 | 1887144 | 0 | 0 | 0 |
| ops | go | warm | 1763940 | 1642960 | 1920282 | 0 | 0 | 0 |
| ops | go | warm | 1871880 | 1871880 | 1871880 | 0 | 0 | 0 |
| ops | go | warm | 1750740 | 1666886 | 1911611 | 0 | 0 | 0 |
| ops | go | warm | 1751882 | 1649467 | 1935882 | 0 | 0 | 0 |
| ops | go | warm | 1852243 | 1852243 | 1852243 | 0 | 0 | 0 |
| ops | go | warm | 1809467 | 1658219 | 1973002 | 0 | 0 | 0 |
| ops | go | warm | 1749047 | 1637369 | 1946616 | 0 | 0 | 0 |
| ops | go | warm | 1752112 | 1752112 | 1752112 | 0 | 0 | 0 |
| ops | go | warm | 1762788 | 1663820 | 1946307 | 0 | 0 | 0 |
| ops | go | warm | 1748340 | 1634133 | 1900900 | 0 | 0 | 0 |
| ops | go | warm | 1677881 | 1677881 | 1677881 | 0 | 0 | 0 |
| ops | go | warm | 1743526 | 1637450 | 1939534 | 0 | 0 | 0 |
| ops | go | warm | 1771915 | 1656947 | 1947138 | 0 | 0 | 0 |
| promises | go | warm | 1680201 | 1680201 | 1680201 | 0 | 0 | 0 |
| promises | go | warm | 1780948 | 1646842 | 2007929 | 0 | 0 | 0 |
| promises | go | warm | 1692324 | 1598200 | 1834434 | 0 | 0 | 0 |
| promises | go | warm | 2140841 | 2140841 | 2140841 | 0 | 0 | 0 |
| promises | go | warm | 1690260 | 1596732 | 1823293 | 0 | 0 | 0 |
| promises | go | warm | 1719695 | 1615814 | 1893851 | 0 | 0 | 0 |
| promises | go | warm | 1613308 | 1613308 | 1613308 | 0 | 0 | 0 |
| promises | go | warm | 1682640 | 1585977 | 1831117 | 0 | 0 | 0 |
| promises | go | warm | 1698856 | 1599242 | 1883366 | 0 | 0 | 0 |
| promises | go | warm | 1621650 | 1621650 | 1621650 | 0 | 0 | 0 |
| promises | go | warm | 1727586 | 1594999 | 1971664 | 0 | 0 | 0 |
| promises | go | warm | 1701246 | 1596792 | 1889434 | 0 | 0 | 0 |
| promises | go | warm | 1688903 | 1688903 | 1688903 | 0 | 0 | 0 |
| promises | go | warm | 1714601 | 1603690 | 1908640 | 0 | 0 | 0 |
| promises | go | warm | 1700293 | 1607954 | 1873093 | 0 | 0 | 0 |
| string_methods | go | warm | 1753646 | 1753646 | 1753646 | 0 | 0 | 0 |
| string_methods | go | warm | 1845089 | 1709136 | 2026097 | 0 | 0 | 0 |
| string_methods | go | warm | 1834163 | 1709246 | 2038797 | 0 | 0 | 0 |
| string_methods | go | warm | 1872210 | 1872210 | 1872210 | 0 | 0 | 0 |
| string_methods | go | warm | 1820427 | 1687815 | 2049162 | 0 | 0 | 0 |
| string_methods | go | warm | 1812281 | 1699713 | 2009221 | 0 | 0 | 0 |
| string_methods | go | warm | 1826809 | 1826809 | 1826809 | 0 | 0 | 0 |
| string_methods | go | warm | 1812682 | 1714737 | 2064220 | 0 | 0 | 0 |
| string_methods | go | warm | 1838482 | 1707593 | 2054517 | 0 | 0 | 0 |
| string_methods | go | warm | 1976333 | 1976333 | 1976333 | 0 | 0 | 0 |
| string_methods | go | warm | 1794258 | 1694983 | 1990901 | 0 | 0 | 0 |
| string_methods | go | warm | 1815367 | 1696111 | 2024625 | 0 | 0 | 0 |
| string_methods | go | warm | 1890135 | 1890135 | 1890135 | 0 | 0 | 0 |
| string_methods | go | warm | 1828052 | 1699628 | 2026589 | 0 | 0 | 0 |
| string_methods | go | warm | 1815657 | 1697374 | 2008094 | 0 | 0 | 0 |
| switch | go | warm | 1905509 | 1905509 | 1905509 | 0 | 0 | 0 |
| switch | go | warm | 1694417 | 1591928 | 1867265 | 0 | 0 | 0 |
| switch | go | warm | 1684239 | 1588988 | 1846376 | 0 | 0 | 0 |
| switch | go | warm | 1705905 | 1705905 | 1705905 | 0 | 0 | 0 |
| switch | go | warm | 1670151 | 1588597 | 1790997 | 0 | 0 | 0 |
| switch | go | warm | 1692114 | 1595600 | 1861725 | 0 | 0 | 0 |
| switch | go | warm | 1717427 | 1717427 | 1717427 | 0 | 0 | 0 |
| switch | go | warm | 1659922 | 1576107 | 1832551 | 0 | 0 | 0 |
| switch | go | warm | 1677381 | 1583723 | 1827185 | 0 | 0 | 0 |
| switch | go | warm | 1762142 | 1762142 | 1762142 | 0 | 0 | 0 |
| switch | go | warm | 1685040 | 1592715 | 1882350 | 0 | 0 | 0 |
| switch | go | warm | 1682735 | 1591242 | 1848199 | 0 | 0 | 0 |
| switch | go | warm | 1764150 | 1764150 | 1764150 | 0 | 0 | 0 |
| switch | go | warm | 1677040 | 1576659 | 1799377 | 0 | 0 | 0 |
| switch | go | warm | 1696827 | 1602764 | 1864912 | 0 | 0 | 0 |
| throws | go | warm | 1831433 | 1831433 | 1831433 | 0 | 0 | 0 |
| throws | go | warm | 1689544 | 1604126 | 1815483 | 0 | 0 | 0 |
| throws | go | warm | 1707021 | 1606356 | 1862187 | 0 | 0 | 0 |
| throws | go | warm | 1805289 | 1805289 | 1805289 | 0 | 0 | 0 |
| throws | go | warm | 1703184 | 1604171 | 1851962 | 0 | 0 | 0 |
| throws | go | warm | 1693882 | 1598295 | 1856365 | 0 | 0 | 0 |
| throws | go | warm | 1650554 | 1650554 | 1650554 | 0 | 0 | 0 |
| throws | go | warm | 1758409 | 1646722 | 1943085 | 0 | 0 | 0 |
| throws | go | warm | 1704107 | 1608594 | 1851226 | 0 | 0 | 0 |
| throws | go | warm | 1735411 | 1735411 | 1735411 | 0 | 0 | 0 |
| throws | go | warm | 1711040 | 1620823 | 1904337 | 0 | 0 | 0 |
| throws | go | warm | 1686933 | 1588346 | 1834269 | 0 | 0 | 0 |
| throws | go | warm | 1894964 | 1894964 | 1894964 | 0 | 0 | 0 |
| throws | go | warm | 1689859 | 1618393 | 1865803 | 0 | 0 | 0 |
| throws | go | warm | 1691463 | 1587735 | 1845585 | 0 | 0 | 0 |
| try_catch | go | warm | 1970177 | 1970177 | 1970177 | 0 | 0 | 0 |
| try_catch | go | warm | 1869034 | 1762457 | 2125200 | 0 | 0 | 0 |
| try_catch | go | warm | 1863464 | 1748109 | 2051561 | 0 | 0 | 0 |
| try_catch | go | warm | 1872616 | 1872616 | 1872616 | 0 | 0 | 0 |
| try_catch | go | warm | 1844793 | 1703661 | 2049137 | 0 | 0 | 0 |
| try_catch | go | warm | 1860408 | 1741592 | 2064566 | 0 | 0 | 0 |
| try_catch | go | warm | 1886768 | 1886768 | 1886768 | 0 | 0 | 0 |
| try_catch | go | warm | 1834233 | 1727135 | 1989789 | 0 | 0 | 0 |
| try_catch | go | warm | 1862156 | 1741808 | 2058374 | 0 | 0 | 0 |
| try_catch | go | warm | 2202803 | 2202803 | 2202803 | 0 | 0 | 0 |
| try_catch | go | warm | 1872085 | 1754302 | 2048761 | 0 | 0 | 0 |
| try_catch | go | warm | 1875025 | 1757147 | 2105789 | 0 | 0 | 0 |
| try_catch | go | warm | 1858610 | 1858610 | 1858610 | 0 | 0 | 0 |
| try_catch | go | warm | 1861505 | 1762367 | 2051591 | 0 | 0 | 0 |
| try_catch | go | warm | 1855168 | 1739794 | 2056315 | 0 | 0 | 0 |
| type_erasure | go | warm | 1778006 | 1778006 | 1778006 | 0 | 0 | 0 |
| type_erasure | go | warm | 1731063 | 1620788 | 1873894 | 0 | 0 | 0 |
| type_erasure | go | warm | 1761129 | 1649929 | 1929514 | 0 | 0 | 0 |
| type_erasure | go | warm | 1792068 | 1792068 | 1792068 | 0 | 0 | 0 |
| type_erasure | go | warm | 1767642 | 1663103 | 1900755 | 0 | 0 | 0 |
| type_erasure | go | warm | 1769064 | 1667287 | 1941316 | 0 | 0 | 0 |
| type_erasure | go | warm | 1617832 | 1617832 | 1617832 | 0 | 0 | 0 |
| type_erasure | go | warm | 1773518 | 1645741 | 1922450 | 0 | 0 | 0 |
| type_erasure | go | warm | 1763689 | 1657393 | 1939333 | 0 | 0 | 0 |
| type_erasure | go | warm | 1864686 | 1864686 | 1864686 | 0 | 0 | 0 |
| type_erasure | go | warm | 1733737 | 1632917 | 1896777 | 0 | 0 | 0 |
| type_erasure | go | warm | 1768493 | 1655529 | 1937640 | 0 | 0 | 0 |
| type_erasure | go | warm | 1839874 | 1839874 | 1839874 | 0 | 0 | 0 |
| type_erasure | go | warm | 1754057 | 1636448 | 1957893 | 0 | 0 | 0 |
| type_erasure | go | warm | 1767201 | 1654943 | 1973527 | 0 | 0 | 0 |
| utilities | go | warm | 2008344 | 2008344 | 2008344 | 0 | 0 | 0 |
| utilities | go | warm | 1709542 | 1616104 | 1884764 | 0 | 0 | 0 |
| utilities | go | warm | 1738542 | 1623367 | 1965062 | 0 | 0 | 0 |
| utilities | go | warm | 1985886 | 1985886 | 1985886 | 0 | 0 | 0 |
| utilities | go | warm | 1849161 | 1720392 | 2119916 | 0 | 0 | 0 |
| utilities | go | warm | 1762232 | 1636809 | 1977441 | 0 | 0 | 0 |
| utilities | go | warm | 1595791 | 1595791 | 1595791 | 0 | 0 | 0 |
| utilities | go | warm | 1733196 | 1629063 | 1914325 | 0 | 0 | 0 |
| utilities | go | warm | 1731839 | 1628678 | 1936057 | 0 | 0 | 0 |
| utilities | go | warm | 1627871 | 1627871 | 1627871 | 0 | 0 | 0 |
| utilities | go | warm | 1724145 | 1612748 | 1920503 | 0 | 0 | 0 |
| utilities | go | warm | 1729088 | 1614506 | 1921814 | 0 | 0 | 0 |
| utilities | go | warm | 1666340 | 1666340 | 1666340 | 0 | 0 | 0 |
| utilities | go | warm | 1805614 | 1664340 | 2009786 | 0 | 0 | 0 |
| utilities | go | warm | 1732490 | 1622055 | 1936548 | 0 | 0 | 0 |
| fib | node | warm-scaled | 22249544 | 0 | 0 | 0 | 42166 | 2 |
| fib | node | warm-scaled | 21350738 | 0 | 0 | 0 | 40970 | 2 |
| fib | node | warm-scaled | 21336390 | 0 | 0 | 0 | 41524 | 2 |
| fib | node | warm-scaled | 21296650 | 0 | 0 | 0 | 41486 | 2 |
| fib | node | warm-scaled | 21653072 | 0 | 0 | 0 | 41224 | 2 |
| fib | node | warm-scaled | 21564663 | 0 | 0 | 0 | 41589 | 2 |
| fib | node | warm-scaled | 21257039 | 0 | 0 | 0 | 41375 | 2 |
| fib | node | warm-scaled | 21378094 | 0 | 0 | 0 | 41613 | 2 |
| fib | node | warm-scaled | 22034610 | 0 | 0 | 0 | 41779 | 2 |
| fib | node | warm-scaled | 21305010 | 0 | 0 | 0 | 41086 | 2 |
| fib | node | warm-scaled | 21290494 | 0 | 0 | 0 | 41464 | 2 |
| fib | node | warm-scaled | 21350708 | 0 | 0 | 0 | 41583 | 2 |
| fib | node | warm-scaled | 21282367 | 0 | 0 | 0 | 40172 | 2 |
| fib | node | warm-scaled | 21420028 | 0 | 0 | 0 | 41224 | 2 |
| fib | node | warm-scaled | 21424728 | 0 | 0 | 0 | 41663 | 2 |
| fib | node | warm-scaled | 21285083 | 0 | 0 | 0 | 41427 | 2 |
| fib | node | warm-scaled | 21615550 | 0 | 0 | 0 | 40825 | 2 |
| fib | node | warm-scaled | 21166687 | 0 | 0 | 0 | 40668 | 2 |
| fib | node | warm-scaled | 21473355 | 0 | 0 | 0 | 41813 | 2 |
| fib | node | warm-scaled | 21340868 | 0 | 0 | 0 | 41553 | 2 |
| array | node | warm-scaled | 903040 | 0 | 0 | 0 | 452 | 2 |
| array | node | warm-scaled | 476565 | 0 | 0 | 0 | -89 | 2 |
| array | node | warm-scaled | 400300 | 0 | 0 | 0 | -15 | 2 |
| array | node | warm-scaled | 367878 | 0 | 0 | 0 | 22 | 2 |
| array | node | warm-scaled | 366826 | 0 | 0 | 0 | 35 | 2 |
| array | node | warm-scaled | 757869 | 0 | 0 | 0 | 251 | 2 |
| array | node | warm-scaled | 493543 | 0 | 0 | 0 | -19 | 2 |
| array | node | warm-scaled | 397966 | 0 | 0 | 0 | -19 | 2 |
| array | node | warm-scaled | 369081 | 0 | 0 | 0 | 21 | 2 |
| array | node | warm-scaled | 364743 | 0 | 0 | 0 | 30 | 2 |
| array | node | warm-scaled | 1016000 | 0 | 0 | 0 | 760 | 2 |
| array | node | warm-scaled | 451513 | 0 | 0 | 0 | -167 | 2 |
| array | node | warm-scaled | 403687 | 0 | 0 | 0 | 7 | 2 |
| array | node | warm-scaled | 365294 | 0 | 0 | 0 | 20 | 2 |
| array | node | warm-scaled | 363230 | 0 | 0 | 0 | 30 | 2 |
| array | node | warm-scaled | 884555 | 0 | 0 | 0 | 236 | 2 |
| array | node | warm-scaled | 484841 | 0 | 0 | 0 | -126 | 2 |
| array | node | warm-scaled | 403597 | 0 | 0 | 0 | -16 | 2 |
| array | node | warm-scaled | 376405 | 0 | 0 | 0 | 34 | 2 |
| array | node | warm-scaled | 360194 | 0 | 0 | 0 | 30 | 2 |
| array | node | warm-scaled | 732776 | 0 | 0 | 0 | 208 | 2 |
| array | node | warm-scaled | 462669 | 0 | 0 | 0 | -133 | 2 |
| array | node | warm-scaled | 401172 | 0 | 0 | 0 | -17 | 2 |
| array | node | warm-scaled | 366456 | 0 | 0 | 0 | 14 | 2 |
| array | node | warm-scaled | 365820 | 0 | 0 | 0 | 42 | 2 |
| string | node | warm-scaled | 1168700 | 0 | 0 | 0 | 524 | 2 |
| string | node | warm-scaled | 729305 | 0 | 0 | 0 | 306 | 2 |
| string | node | warm-scaled | 647369 | 0 | 0 | 0 | 473 | 2 |
| string | node | warm-scaled | 605379 | 0 | 0 | 0 | 497 | 2 |
| string | node | warm-scaled | 605450 | 0 | 0 | 0 | 518 | 2 |
| string | node | warm-scaled | 1153546 | 0 | 0 | 0 | 746 | 2 |
| string | node | warm-scaled | 708826 | 0 | 0 | 0 | 350 | 2 |
| string | node | warm-scaled | 642696 | 0 | 0 | 0 | 486 | 2 |
| string | node | warm-scaled | 616772 | 0 | 0 | 0 | 526 | 2 |
| string | node | warm-scaled | 603937 | 0 | 0 | 0 | 518 | 2 |
| string | node | warm-scaled | 1018284 | 0 | 0 | 0 | 664 | 2 |
| string | node | warm-scaled | 720132 | 0 | 0 | 0 | 336 | 2 |
| string | node | warm-scaled | 647274 | 0 | 0 | 0 | 493 | 2 |
| string | node | warm-scaled | 602013 | 0 | 0 | 0 | 499 | 2 |
| string | node | warm-scaled | 602795 | 0 | 0 | 0 | 514 | 2 |
| string | node | warm-scaled | 1042359 | 0 | 0 | 0 | 585 | 2 |
| string | node | warm-scaled | 739164 | 0 | 0 | 0 | 312 | 2 |
| string | node | warm-scaled | 650886 | 0 | 0 | 0 | 498 | 2 |
| string | node | warm-scaled | 600781 | 0 | 0 | 0 | 497 | 2 |
| string | node | warm-scaled | 612433 | 0 | 0 | 0 | 531 | 2 |
| string | node | warm-scaled | 1206261 | 0 | 0 | 0 | 1119 | 2 |
| string | node | warm-scaled | 744604 | 0 | 0 | 0 | 357 | 2 |
| string | node | warm-scaled | 649829 | 0 | 0 | 0 | 482 | 2 |
| string | node | warm-scaled | 608305 | 0 | 0 | 0 | 508 | 2 |
| string | node | warm-scaled | 600565 | 0 | 0 | 0 | 511 | 2 |
| json | node | warm-scaled | 2648264 | 0 | 0 | 0 | 3389 | 2 |
| json | node | warm-scaled | 1983571 | 0 | 0 | 0 | 2817 | 2 |
| json | node | warm-scaled | 1992163 | 0 | 0 | 0 | 3135 | 2 |
| json | node | warm-scaled | 1965593 | 0 | 0 | 0 | 3132 | 2 |
| json | node | warm-scaled | 2681713 | 0 | 0 | 0 | 3686 | 2 |
| json | node | warm-scaled | 2107682 | 0 | 0 | 0 | 2963 | 2 |
| json | node | warm-scaled | 1958739 | 0 | 0 | 0 | 3101 | 2 |
| json | node | warm-scaled | 1982445 | 0 | 0 | 0 | 3195 | 2 |
| json | node | warm-scaled | 2557482 | 0 | 0 | 0 | 3594 | 2 |
| json | node | warm-scaled | 2044703 | 0 | 0 | 0 | 3022 | 2 |
| json | node | warm-scaled | 1991913 | 0 | 0 | 0 | 3132 | 2 |
| json | node | warm-scaled | 1944563 | 0 | 0 | 0 | 3111 | 2 |
| json | node | warm-scaled | 2782104 | 0 | 0 | 0 | 3625 | 2 |
| json | node | warm-scaled | 1987264 | 0 | 0 | 0 | 2725 | 2 |
| json | node | warm-scaled | 1994668 | 0 | 0 | 0 | 3148 | 2 |
| json | node | warm-scaled | 1961796 | 0 | 0 | 0 | 3146 | 2 |
| json | node | warm-scaled | 2830927 | 0 | 0 | 0 | 4218 | 2 |
| json | node | warm-scaled | 2027781 | 0 | 0 | 0 | 2880 | 2 |
| json | node | warm-scaled | 1943741 | 0 | 0 | 0 | 3066 | 2 |
| json | node | warm-scaled | 1917451 | 0 | 0 | 0 | 3050 | 2 |
| promises | node | warm-scaled | 950235 | 0 | 0 | 0 | 342 | 2 |
| promises | node | warm-scaled | 564502 | 0 | 0 | 0 | -37 | 2 |
| promises | node | warm-scaled | 496663 | 0 | 0 | 0 | 182 | 2 |
| promises | node | warm-scaled | 452479 | 0 | 0 | 0 | 191 | 2 |
| promises | node | warm-scaled | 452680 | 0 | 0 | 0 | 206 | 2 |
| promises | node | warm-scaled | 892616 | 0 | 0 | 0 | 374 | 2 |
| promises | node | warm-scaled | 553662 | 0 | 0 | 0 | -43 | 2 |
| promises | node | warm-scaled | 493608 | 0 | 0 | 0 | 186 | 2 |
| promises | node | warm-scaled | 457469 | 0 | 0 | 0 | 207 | 2 |
| promises | node | warm-scaled | 453461 | 0 | 0 | 0 | 219 | 2 |
| promises | node | warm-scaled | 999167 | 0 | 0 | 0 | 700 | 2 |
| promises | node | warm-scaled | 562178 | 0 | 0 | 0 | 4 | 2 |
| promises | node | warm-scaled | 499649 | 0 | 0 | 0 | 199 | 2 |
| promises | node | warm-scaled | 453912 | 0 | 0 | 0 | 193 | 2 |
| promises | node | warm-scaled | 452419 | 0 | 0 | 0 | 207 | 2 |
| promises | node | warm-scaled | 948602 | 0 | 0 | 0 | 186 | 2 |
| promises | node | warm-scaled | 587626 | 0 | 0 | 0 | 31 | 2 |
| promises | node | warm-scaled | 501819 | 0 | 0 | 0 | 160 | 2 |
| promises | node | warm-scaled | 452880 | 0 | 0 | 0 | 195 | 2 |
| promises | node | warm-scaled | 454508 | 0 | 0 | 0 | 215 | 2 |
| promises | node | warm-scaled | 937490 | 0 | 0 | 0 | 135 | 2 |
| promises | node | warm-scaled | 582706 | 0 | 0 | 0 | 85 | 2 |
| promises | node | warm-scaled | 500210 | 0 | 0 | 0 | 188 | 2 |
| promises | node | warm-scaled | 452209 | 0 | 0 | 0 | 196 | 2 |
| promises | node | warm-scaled | 446143 | 0 | 0 | 0 | 197 | 2 |
| fib | go | warm-scaled | 11706432 | 0 | 0 | 0 | 18012 | 0 |
| fib | go | warm-scaled | 11364343 | 0 | 0 | 0 | 19493 | 0 |
| fib | go | warm-scaled | 11758501 | 0 | 0 | 0 | 19802 | 0 |
| fib | go | warm-scaled | 11380207 | 0 | 0 | 0 | 19389 | 0 |
| fib | go | warm-scaled | 14053148 | 0 | 0 | 0 | 23842 | 0 |
| fib | go | warm-scaled | 11344624 | 0 | 0 | 0 | 19424 | 0 |
| fib | go | warm-scaled | 11370995 | 0 | 0 | 0 | 19320 | 0 |
| fib | go | warm-scaled | 11373429 | 0 | 0 | 0 | 18176 | 0 |
| fib | go | warm-scaled | 11390853 | 0 | 0 | 0 | 19581 | 0 |
| fib | go | warm-scaled | 11094490 | 0 | 0 | 0 | 18195 | 0 |
| fib | go | warm-scaled | 11382612 | 0 | 0 | 0 | 19505 | 0 |
| array | go | warm-scaled | 2279840 | 0 | 0 | 0 | 346 | 0 |
| array | go | warm-scaled | 1857167 | 0 | 0 | 0 | 375 | 0 |
| array | go | warm-scaled | 1850725 | 0 | 0 | 0 | 331 | 0 |
| array | go | warm-scaled | 1891798 | 0 | 0 | 0 | 369 | 0 |
| array | go | warm-scaled | 1858179 | 0 | 0 | 0 | 323 | 0 |
| array | go | warm-scaled | 1878532 | 0 | 0 | 0 | 438 | 0 |
| array | go | warm-scaled | 1792389 | 0 | 0 | 0 | -148 | 0 |
| array | go | warm-scaled | 1858118 | 0 | 0 | 0 | 391 | 0 |
| array | go | warm-scaled | 1843176 | 0 | 0 | 0 | 339 | 0 |
| array | go | warm-scaled | 1892930 | 0 | 0 | 0 | 76 | 0 |
| array | go | warm-scaled | 1867196 | 0 | 0 | 0 | 360 | 0 |
| array | go | warm-scaled | 1911410 | 0 | 0 | 0 | 494 | 0 |
| array | go | warm-scaled | 2083026 | 0 | 0 | 0 | 394 | 0 |
| array | go | warm-scaled | 1908068 | 0 | 0 | 0 | 451 | 0 |
| array | go | warm-scaled | 1888105 | 0 | 0 | 0 | 401 | 0 |
| string | go | warm-scaled | 2627640 | 0 | 0 | 0 | 798 | 0 |
| string | go | warm-scaled | 2025737 | 0 | 0 | 0 | 667 | 0 |
| string | go | warm-scaled | 2057934 | 0 | 0 | 0 | 672 | 0 |
| string | go | warm-scaled | 2117461 | 0 | 0 | 0 | 426 | 0 |
| string | go | warm-scaled | 2050825 | 0 | 0 | 0 | 642 | 0 |
| string | go | warm-scaled | 2054401 | 0 | 0 | 0 | 703 | 0 |
| string | go | warm-scaled | 2128712 | 0 | 0 | 0 | 552 | 0 |
| string | go | warm-scaled | 2058660 | 0 | 0 | 0 | 706 | 0 |
| string | go | warm-scaled | 2026058 | 0 | 0 | 0 | 660 | 0 |
| string | go | warm-scaled | 2559000 | 0 | 0 | 0 | 978 | 0 |
| string | go | warm-scaled | 2036513 | 0 | 0 | 0 | 539 | 0 |
| string | go | warm-scaled | 2036458 | 0 | 0 | 0 | 670 | 0 |
| string | go | warm-scaled | 2196201 | 0 | 0 | 0 | 549 | 0 |
| string | go | warm-scaled | 2058870 | 0 | 0 | 0 | 726 | 0 |
| string | go | warm-scaled | 2051155 | 0 | 0 | 0 | 673 | 0 |
| json | go | warm-scaled | 4219036 | 0 | 0 | 0 | 3682 | 0 |
| json | go | warm-scaled | 4047917 | 0 | 0 | 0 | 4694 | 0 |
| json | go | warm-scaled | 4070736 | 0 | 0 | 0 | 4805 | 0 |
| json | go | warm-scaled | 4034351 | 0 | 0 | 0 | 4343 | 0 |
| json | go | warm-scaled | 4044090 | 0 | 0 | 0 | 4657 | 0 |
| json | go | warm-scaled | 4060656 | 0 | 0 | 0 | 4767 | 0 |
| json | go | warm-scaled | 4319658 | 0 | 0 | 0 | 4479 | 0 |
| json | go | warm-scaled | 4056700 | 0 | 0 | 0 | 4704 | 0 |
| json | go | warm-scaled | 4057821 | 0 | 0 | 0 | 4788 | 0 |
| json | go | warm-scaled | 4019133 | 0 | 0 | 0 | 3607 | 0 |
| json | go | warm-scaled | 4018467 | 0 | 0 | 0 | 4694 | 0 |
| json | go | warm-scaled | 4030293 | 0 | 0 | 0 | 4664 | 0 |
| json | go | warm-scaled | 4373796 | 0 | 0 | 0 | 4724 | 0 |
| json | go | warm-scaled | 4017941 | 0 | 0 | 0 | 4648 | 0 |
| json | go | warm-scaled | 4014223 | 0 | 0 | 0 | 4715 | 0 |
| promises | go | warm-scaled | 2373317 | 0 | 0 | 0 | -281 | 0 |
| promises | go | warm-scaled | 2287764 | 0 | 0 | 0 | 1118 | 0 |
| promises | go | warm-scaled | 2137435 | 0 | 0 | 0 | 901 | 0 |
| promises | go | warm-scaled | 2118184 | 0 | 0 | 0 | 363 | 0 |
| promises | go | warm-scaled | 2125411 | 0 | 0 | 0 | 860 | 0 |
| promises | go | warm-scaled | 2120252 | 0 | 0 | 0 | 783 | 0 |
| promises | go | warm-scaled | 2381777 | 0 | 0 | 0 | 1204 | 0 |
| promises | go | warm-scaled | 2150830 | 0 | 0 | 0 | 831 | 0 |
| promises | go | warm-scaled | 2172526 | 0 | 0 | 0 | 953 | 0 |
| promises | go | warm-scaled | 2278467 | 0 | 0 | 0 | 777 | 0 |
| promises | go | warm-scaled | 2097598 | 0 | 0 | 0 | 775 | 0 |
| promises | go | warm-scaled | 2097488 | 0 | 0 | 0 | 748 | 0 |
| promises | go | warm-scaled | 2277511 | 0 | 0 | 0 | 794 | 0 |
| promises | go | warm-scaled | 2143381 | 0 | 0 | 0 | 741 | 0 |
| promises | go | warm-scaled | 2136057 | 0 | 0 | 0 | 861 | 0 |
| apis | go | hot | 242866 | 242866 | 242866 | 26000 | 0 | 0 |
| apis | go | hot | 265769 | 234159 | 311150 | 26810 | 0 | 0 |
| apis | go | hot | 271495 | 232782 | 303337 | 24809 | 0 | 0 |
| apis | go | hot | 356337 | 356337 | 356337 | 43000 | 0 | 0 |
| apis | go | hot | 255395 | 219191 | 291233 | 27740 | 0 | 0 |
| apis | go | hot | 270333 | 231750 | 300491 | 24530 | 0 | 0 |
| apis | go | hot | 334886 | 334886 | 334886 | 49000 | 0 | 0 |
| apis | go | hot | 255205 | 215089 | 293583 | 27630 | 0 | 0 |
| apis | go | hot | 270874 | 232015 | 302269 | 24478 | 0 | 0 |
| apis | go | hot | 344674 | 344674 | 344674 | 42000 | 0 | 0 |
| apis | go | hot | 256242 | 216351 | 306312 | 29250 | 0 | 0 |
| apis | go | hot | 266225 | 226159 | 298553 | 24968 | 0 | 0 |
| apis | go | hot | 408385 | 408385 | 408385 | 55000 | 0 | 0 |
| apis | go | hot | 255685 | 216937 | 298938 | 27760 | 0 | 0 |
| apis | go | hot | 265920 | 228915 | 299550 | 25066 | 0 | 0 |
| array_methods | go | hot | 394153 | 394153 | 394153 | 93000 | 0 | 0 |
| array_methods | go | hot | 300840 | 259563 | 370795 | 77440 | 0 | 0 |
| array_methods | go | hot | 301182 | 261963 | 360859 | 67733 | 0 | 0 |
| array_methods | go | hot | 423615 | 423615 | 423615 | 65000 | 0 | 0 |
| array_methods | go | hot | 316616 | 268274 | 387246 | 82530 | 0 | 0 |
| array_methods | go | hot | 299940 | 263952 | 357168 | 66868 | 0 | 0 |
| array_methods | go | hot | 389099 | 389099 | 389099 | 122000 | 0 | 0 |
| array_methods | go | hot | 307023 | 242902 | 372052 | 77150 | 0 | 0 |
| array_methods | go | hot | 302219 | 265094 | 359934 | 67570 | 0 | 0 |
| array_methods | go | hot | 301141 | 301141 | 301141 | 73000 | 0 | 0 |
| array_methods | go | hot | 309077 | 272958 | 386234 | 78590 | 0 | 0 |
| array_methods | go | hot | 303476 | 267388 | 361492 | 66809 | 0 | 0 |
| array_methods | go | hot | 316110 | 316110 | 316110 | 73000 | 0 | 0 |
| array_methods | go | hot | 307423 | 277266 | 375123 | 77080 | 0 | 0 |
| array_methods | go | hot | 302554 | 264527 | 360374 | 67518 | 0 | 0 |
| async | go | hot | 514772 | 514772 | 514772 | 195000 | 0 | 0 |
| async | go | hot | 421926 | 338442 | 540782 | 174020 | 0 | 0 |
| async | go | hot | 412514 | 330407 | 522969 | 152964 | 0 | 0 |
| async | go | hot | 444113 | 444113 | 444113 | 153000 | 0 | 0 |
| async | go | hot | 414753 | 334901 | 523614 | 180560 | 0 | 0 |
| async | go | hot | 420253 | 332241 | 535287 | 159649 | 0 | 0 |
| async | go | hot | 728964 | 728964 | 728964 | 323000 | 0 | 0 |
| async | go | hot | 417718 | 333238 | 603732 | 182080 | 0 | 0 |
| async | go | hot | 414858 | 332777 | 524211 | 154164 | 0 | 0 |
| async | go | hot | 584109 | 584109 | 584109 | 183000 | 0 | 0 |
| async | go | hot | 416572 | 343978 | 561361 | 184450 | 0 | 0 |
| async | go | hot | 413731 | 332061 | 538573 | 155475 | 0 | 0 |
| async | go | hot | 508827 | 508827 | 508827 | 160000 | 0 | 0 |
| async | go | hot | 440992 | 345461 | 564592 | 184350 | 0 | 0 |
| async | go | hot | 417012 | 332301 | 539509 | 159292 | 0 | 0 |
| for_of | go | hot | 705314 | 705314 | 705314 | 218000 | 0 | 0 |
| for_of | go | hot | 309247 | 267207 | 386014 | 92060 | 0 | 0 |
| for_of | go | hot | 299514 | 261457 | 361883 | 67058 | 0 | 0 |
| for_of | go | hot | 326930 | 326930 | 326930 | 81000 | 0 | 0 |
| for_of | go | hot | 303672 | 259538 | 364702 | 81340 | 0 | 0 |
| for_of | go | hot | 298392 | 262158 | 356528 | 64340 | 0 | 0 |
| for_of | go | hot | 453270 | 453270 | 453270 | 105000 | 0 | 0 |
| for_of | go | hot | 306933 | 259122 | 374331 | 77610 | 0 | 0 |
| for_of | go | hot | 298862 | 259493 | 362739 | 66681 | 0 | 0 |
| for_of | go | hot | 296182 | 296182 | 296182 | 77000 | 0 | 0 |
| for_of | go | hot | 312874 | 267959 | 404909 | 86480 | 0 | 0 |
| for_of | go | hot | 297690 | 257829 | 359327 | 67734 | 0 | 0 |
| for_of | go | hot | 457920 | 457920 | 457920 | 104000 | 0 | 0 |
| for_of | go | hot | 310454 | 255460 | 395380 | 93870 | 0 | 0 |
| for_of | go | hot | 297936 | 260756 | 357439 | 66080 | 0 | 0 |
| generics | go | hot | 378895 | 378895 | 378895 | 46000 | 0 | 0 |
| generics | go | hot | 264022 | 225890 | 300711 | 15430 | 0 | 0 |
| generics | go | hot | 261070 | 221560 | 294855 | 14276 | 0 | 0 |
| generics | go | hot | 362583 | 362583 | 362583 | 38000 | 0 | 0 |
| generics | go | hot | 253417 | 232312 | 292075 | 15400 | 0 | 0 |
| generics | go | hot | 261056 | 221039 | 292676 | 14269 | 0 | 0 |
| generics | go | hot | 378719 | 378719 | 378719 | 44000 | 0 | 0 |
| generics | go | hot | 248943 | 213195 | 303677 | 15240 | 0 | 0 |
| generics | go | hot | 266155 | 225308 | 298080 | 14538 | 0 | 0 |
| generics | go | hot | 318375 | 318375 | 318375 | 33000 | 0 | 0 |
| generics | go | hot | 258536 | 221370 | 301933 | 15270 | 0 | 0 |
| generics | go | hot | 260861 | 220549 | 294509 | 14410 | 0 | 0 |
| generics | go | hot | 331840 | 331840 | 331840 | 34000 | 0 | 0 |
| generics | go | hot | 265825 | 226655 | 307614 | 15370 | 0 | 0 |
| generics | go | hot | 259614 | 219938 | 294345 | 14496 | 0 | 0 |
| microtasks | go | hot | 416927 | 416927 | 416927 | 22000 | 0 | 0 |
| microtasks | go | hot | 251458 | 214572 | 284586 | 11600 | 0 | 0 |
| microtasks | go | hot | 259417 | 220514 | 292645 | 10776 | 0 | 0 |
| microtasks | go | hot | 313880 | 313880 | 313880 | 19000 | 0 | 0 |
| microtasks | go | hot | 255781 | 219988 | 292711 | 16540 | 0 | 0 |
| microtasks | go | hot | 255986 | 218636 | 295195 | 10779 | 0 | 0 |
| microtasks | go | hot | 353226 | 353226 | 353226 | 40000 | 0 | 0 |
| microtasks | go | hot | 251267 | 223094 | 279039 | 10950 | 0 | 0 |
| microtasks | go | hot | 261136 | 220969 | 293873 | 10819 | 0 | 0 |
| microtasks | go | hot | 325488 | 325488 | 325488 | 23000 | 0 | 0 |
| microtasks | go | hot | 254879 | 232938 | 292240 | 11070 | 0 | 0 |
| microtasks | go | hot | 256557 | 219697 | 293413 | 10987 | 0 | 0 |
| microtasks | go | hot | 328544 | 328544 | 328544 | 22000 | 0 | 0 |
| microtasks | go | hot | 249023 | 214778 | 289284 | 10940 | 0 | 0 |
| microtasks | go | hot | 255726 | 214838 | 291955 | 10849 | 0 | 0 |
| modules | go | hot | 390888 | 390888 | 390888 | 13000 | 0 | 0 |
| modules | go | hot | 260440 | 214863 | 305495 | 6390 | 0 | 0 |
| modules | go | hot | 258982 | 215900 | 293447 | 6310 | 0 | 0 |
| modules | go | hot | 371645 | 371645 | 371645 | 10000 | 0 | 0 |
| modules | go | hot | 240437 | 197285 | 286555 | 6320 | 0 | 0 |
| modules | go | hot | 257825 | 213561 | 293778 | 6282 | 0 | 0 |
| modules | go | hot | 313786 | 313786 | 313786 | 10000 | 0 | 0 |
| modules | go | hot | 249143 | 204754 | 286334 | 6170 | 0 | 0 |
| modules | go | hot | 255160 | 211863 | 292190 | 6283 | 0 | 0 |
| modules | go | hot | 365199 | 365199 | 365199 | 13000 | 0 | 0 |
| modules | go | hot | 246222 | 213700 | 285347 | 6280 | 0 | 0 |
| modules | go | hot | 260100 | 217914 | 293828 | 6346 | 0 | 0 |
| modules | go | hot | 257319 | 257319 | 257319 | 11000 | 0 | 0 |
| modules | go | hot | 248572 | 199609 | 278359 | 6590 | 0 | 0 |
| modules | go | hot | 260289 | 217394 | 295366 | 6262 | 0 | 0 |
| ops | go | hot | 367147 | 367147 | 367147 | 63000 | 0 | 0 |
| ops | go | hot | 261707 | 227261 | 309257 | 35910 | 0 | 0 |
| ops | go | hot | 269792 | 228895 | 307329 | 33019 | 0 | 0 |
| ops | go | hot | 471065 | 471065 | 471065 | 62000 | 0 | 0 |
| ops | go | hot | 260455 | 220073 | 308195 | 35110 | 0 | 0 |
| ops | go | hot | 269491 | 225875 | 306983 | 32709 | 0 | 0 |
| ops | go | hot | 265775 | 265775 | 265775 | 29000 | 0 | 0 |
| ops | go | hot | 265875 | 230918 | 329867 | 34410 | 0 | 0 |
| ops | go | hot | 270038 | 227652 | 306877 | 32774 | 0 | 0 |
| ops | go | hot | 327963 | 327963 | 327963 | 29000 | 0 | 0 |
| ops | go | hot | 260399 | 219242 | 300310 | 36200 | 0 | 0 |
| ops | go | hot | 268591 | 228013 | 303466 | 32715 | 0 | 0 |
| ops | go | hot | 368670 | 368670 | 368670 | 57000 | 0 | 0 |
| ops | go | hot | 263019 | 224040 | 323534 | 36780 | 0 | 0 |
| ops | go | hot | 268205 | 225158 | 303061 | 32521 | 0 | 0 |
| promises | go | hot | 336419 | 336419 | 336419 | 31000 | 0 | 0 |
| promises | go | hot | 253071 | 218445 | 291483 | 15620 | 0 | 0 |
| promises | go | hot | 262579 | 220693 | 296182 | 14052 | 0 | 0 |
| promises | go | hot | 330198 | 330198 | 330198 | 27000 | 0 | 0 |
| promises | go | hot | 252525 | 212258 | 287391 | 15950 | 0 | 0 |
| promises | go | hot | 264968 | 220549 | 294485 | 13969 | 0 | 0 |
| promises | go | hot | 413836 | 413836 | 413836 | 33000 | 0 | 0 |
| promises | go | hot | 246408 | 211803 | 280362 | 15990 | 0 | 0 |
| promises | go | hot | 262328 | 221510 | 293432 | 13943 | 0 | 0 |
| promises | go | hot | 414808 | 414808 | 414808 | 35000 | 0 | 0 |
| promises | go | hot | 252254 | 219322 | 288533 | 15830 | 0 | 0 |
| promises | go | hot | 261797 | 221680 | 293663 | 13943 | 0 | 0 |
| promises | go | hot | 384019 | 384019 | 384019 | 29000 | 0 | 0 |
| promises | go | hot | 249965 | 209713 | 293818 | 15770 | 0 | 0 |
| promises | go | hot | 259724 | 218405 | 294179 | 14227 | 0 | 0 |
| string_methods | go | hot | 258301 | 258301 | 258301 | 57000 | 0 | 0 |
| string_methods | go | hot | 295366 | 248322 | 326721 | 68710 | 0 | 0 |
| string_methods | go | hot | 291013 | 255466 | 341668 | 59180 | 0 | 0 |
| string_methods | go | hot | 361662 | 361662 | 361662 | 78000 | 0 | 0 |
| string_methods | go | hot | 286369 | 242200 | 348031 | 70920 | 0 | 0 |
| string_methods | go | hot | 292586 | 254774 | 346493 | 60057 | 0 | 0 |
| string_methods | go | hot | 303577 | 303577 | 303577 | 56000 | 0 | 0 |
| string_methods | go | hot | 299999 | 257629 | 334656 | 66220 | 0 | 0 |
| string_methods | go | hot | 293032 | 255836 | 343903 | 58106 | 0 | 0 |
| string_methods | go | hot | 363866 | 363866 | 363866 | 83000 | 0 | 0 |
| string_methods | go | hot | 295075 | 261020 | 342565 | 66070 | 0 | 0 |
| string_methods | go | hot | 294339 | 257819 | 347690 | 59638 | 0 | 0 |
| string_methods | go | hot | 358777 | 358777 | 358777 | 79000 | 0 | 0 |
| string_methods | go | hot | 302274 | 271726 | 394515 | 69250 | 0 | 0 |
| string_methods | go | hot | 295280 | 259552 | 345456 | 59213 | 0 | 0 |
| switch | go | hot | 343302 | 343302 | 343302 | 17000 | 0 | 0 |
| switch | go | hot | 255150 | 210184 | 290502 | 8710 | 0 | 0 |
| switch | go | hot | 259172 | 217583 | 295125 | 9272 | 0 | 0 |
| switch | go | hot | 319637 | 319637 | 319637 | 16000 | 0 | 0 |
| switch | go | hot | 250515 | 224431 | 280312 | 8830 | 0 | 0 |
| switch | go | hot | 262729 | 219877 | 298021 | 9304 | 0 | 0 |
| switch | go | hot | 381118 | 381118 | 381118 | 20000 | 0 | 0 |
| switch | go | hot | 265113 | 218655 | 303286 | 9190 | 0 | 0 |
| switch | go | hot | 257785 | 216100 | 294434 | 9189 | 0 | 0 |
| switch | go | hot | 274657 | 274657 | 274657 | 8000 | 0 | 0 |
| switch | go | hot | 250827 | 214778 | 298587 | 9050 | 0 | 0 |
| switch | go | hot | 265018 | 218279 | 295973 | 9179 | 0 | 0 |
| switch | go | hot | 390050 | 390050 | 390050 | 19000 | 0 | 0 |
| switch | go | hot | 249704 | 196904 | 281515 | 9150 | 0 | 0 |
| switch | go | hot | 263199 | 218855 | 295211 | 9154 | 0 | 0 |
| throws | go | hot | 327572 | 327572 | 327572 | 35000 | 0 | 0 |
| throws | go | hot | 253341 | 225128 | 283619 | 15170 | 0 | 0 |
| throws | go | hot | 264753 | 224867 | 297846 | 14087 | 0 | 0 |
| throws | go | hot | 404313 | 404313 | 404313 | 48000 | 0 | 0 |
| throws | go | hot | 259548 | 232892 | 298047 | 14940 | 0 | 0 |
| throws | go | hot | 263650 | 222187 | 297646 | 14082 | 0 | 0 |
| throws | go | hot | 370243 | 370243 | 370243 | 43000 | 0 | 0 |
| throws | go | hot | 259378 | 218450 | 289796 | 15450 | 0 | 0 |
| throws | go | hot | 262463 | 222413 | 296874 | 13959 | 0 | 0 |
| throws | go | hot | 373805 | 373805 | 373805 | 44000 | 0 | 0 |
| throws | go | hot | 252394 | 211522 | 280117 | 14400 | 0 | 0 |
| throws | go | hot | 262063 | 222993 | 294539 | 14190 | 0 | 0 |
| throws | go | hot | 612834 | 612834 | 612834 | 46000 | 0 | 0 |
| throws | go | hot | 249364 | 200601 | 285577 | 14460 | 0 | 0 |
| throws | go | hot | 265885 | 224527 | 299088 | 14310 | 0 | 0 |
| try_catch | go | hot | 454904 | 454904 | 454904 | 85000 | 0 | 0 |
| try_catch | go | hot | 296920 | 259603 | 351047 | 62060 | 0 | 0 |
| try_catch | go | hot | 296553 | 261000 | 352930 | 53217 | 0 | 0 |
| try_catch | go | hot | 404619 | 404619 | 404619 | 78000 | 0 | 0 |
| try_catch | go | hot | 300185 | 269402 | 348827 | 60410 | 0 | 0 |
| try_catch | go | hot | 296313 | 260725 | 352810 | 52859 | 0 | 0 |
| try_catch | go | hot | 636850 | 636850 | 636850 | 151000 | 0 | 0 |
| try_catch | go | hot | 294801 | 256837 | 352429 | 62800 | 0 | 0 |
| try_catch | go | hot | 296383 | 260595 | 350461 | 52905 | 0 | 0 |
| try_catch | go | hot | 388217 | 388217 | 388217 | 76000 | 0 | 0 |
| try_catch | go | hot | 309067 | 270724 | 379701 | 66410 | 0 | 0 |
| try_catch | go | hot | 296714 | 261897 | 354063 | 52269 | 0 | 0 |
| try_catch | go | hot | 375643 | 375643 | 375643 | 81000 | 0 | 0 |
| try_catch | go | hot | 299208 | 262529 | 350686 | 61800 | 0 | 0 |
| try_catch | go | hot | 296734 | 260705 | 356132 | 53228 | 0 | 0 |
| type_erasure | go | hot | 391548 | 391548 | 391548 | 59000 | 0 | 0 |
| type_erasure | go | hot | 267628 | 228635 | 301202 | 26130 | 0 | 0 |
| type_erasure | go | hot | 266396 | 228374 | 297851 | 22785 | 0 | 0 |
| type_erasure | go | hot | 351848 | 351848 | 351848 | 54000 | 0 | 0 |
| type_erasure | go | hot | 251457 | 225408 | 290722 | 26820 | 0 | 0 |
| type_erasure | go | hot | 268629 | 227993 | 300240 | 23061 | 0 | 0 |
| type_erasure | go | hot | 273449 | 273449 | 273449 | 24000 | 0 | 0 |
| type_erasure | go | hot | 264077 | 225087 | 296603 | 26520 | 0 | 0 |
| type_erasure | go | hot | 268300 | 227842 | 297470 | 22425 | 0 | 0 |
| type_erasure | go | hot | 261563 | 261563 | 261563 | 25000 | 0 | 0 |
| type_erasure | go | hot | 262428 | 231299 | 294800 | 27240 | 0 | 0 |
| type_erasure | go | hot | 269702 | 230979 | 298763 | 23069 | 0 | 0 |
| type_erasure | go | hot | 222463 | 222463 | 222463 | 26000 | 0 | 0 |
| type_erasure | go | hot | 261577 | 234276 | 307173 | 26380 | 0 | 0 |
| type_erasure | go | hot | 270504 | 232131 | 304578 | 23849 | 0 | 0 |
| utilities | go | hot | 357819 | 357819 | 357819 | 49000 | 0 | 0 |
| utilities | go | hot | 258637 | 229020 | 306697 | 31310 | 0 | 0 |
| utilities | go | hot | 271376 | 232231 | 302114 | 27481 | 0 | 0 |
| utilities | go | hot | 346197 | 346197 | 346197 | 54000 | 0 | 0 |
| utilities | go | hot | 269071 | 219356 | 308832 | 30610 | 0 | 0 |
| utilities | go | hot | 271806 | 232211 | 306181 | 27673 | 0 | 0 |
| utilities | go | hot | 344399 | 344399 | 344399 | 50000 | 0 | 0 |
| utilities | go | hot | 250495 | 194890 | 289971 | 29260 | 0 | 0 |
| utilities | go | hot | 268685 | 229887 | 299764 | 27577 | 0 | 0 |
| utilities | go | hot | 441428 | 441428 | 441428 | 90000 | 0 | 0 |
| utilities | go | hot | 258942 | 216382 | 298407 | 30150 | 0 | 0 |
| utilities | go | hot | 271605 | 232196 | 303301 | 27851 | 0 | 0 |
| utilities | go | hot | 303105 | 303105 | 303105 | 50000 | 0 | 0 |
| utilities | go | hot | 270524 | 230277 | 304879 | 29780 | 0 | 0 |
| utilities | go | hot | 267488 | 226455 | 300916 | 27477 | 0 | 0 |
| fib | go | hot-scaled | 10672382 | 0 | 0 | 0 | 20495 | 0 |
| fib | go | hot-scaled | 10581355 | 0 | 0 | 0 | 20674 | 0 |
| fib | go | hot-scaled | 10599505 | 0 | 0 | 0 | 20703 | 0 |
| fib | go | hot-scaled | 10479230 | 0 | 0 | 0 | 20092 | 0 |
| fib | go | hot-scaled | 10550618 | 0 | 0 | 0 | 20634 | 0 |
| fib | go | hot-scaled | 10615215 | 0 | 0 | 0 | 20750 | 0 |
| fib | go | hot-scaled | 10430468 | 0 | 0 | 0 | 19934 | 0 |
| fib | go | hot-scaled | 10597230 | 0 | 0 | 0 | 20726 | 0 |
| fib | go | hot-scaled | 10605671 | 0 | 0 | 0 | 20757 | 0 |
| fib | go | hot-scaled | 10663392 | 0 | 0 | 0 | 20498 | 0 |
| fib | go | hot-scaled | 10575133 | 0 | 0 | 0 | 20673 | 0 |
| fib | go | hot-scaled | 10633254 | 0 | 0 | 0 | 20789 | 0 |
| fib | go | hot-scaled | 11187330 | 0 | 0 | 0 | 21602 | 0 |
| fib | go | hot-scaled | 10613160 | 0 | 0 | 0 | 20723 | 0 |
| fib | go | hot-scaled | 10559673 | 0 | 0 | 0 | 20614 | 0 |
| array | go | hot-scaled | 534465 | 0 | 0 | 0 | 396 | 0 |
| array | go | hot-scaled | 383578 | 0 | 0 | 0 | 266 | 0 |
| array | go | hot-scaled | 348427 | 0 | 0 | 0 | 173 | 0 |
| array | go | hot-scaled | 492014 | 0 | 0 | 0 | 332 | 0 |
| array | go | hot-scaled | 377788 | 0 | 0 | 0 | 246 | 0 |
| array | go | hot-scaled | 351938 | 0 | 0 | 0 | 185 | 0 |
| array | go | hot-scaled | 505114 | 0 | 0 | 0 | 389 | 0 |
| array | go | hot-scaled | 398136 | 0 | 0 | 0 | 309 | 0 |
| array | go | hot-scaled | 349698 | 0 | 0 | 0 | 178 | 0 |
| array | go | hot-scaled | 470784 | 0 | 0 | 0 | 142 | 0 |
| array | go | hot-scaled | 397165 | 0 | 0 | 0 | 292 | 0 |
| array | go | hot-scaled | 350846 | 0 | 0 | 0 | 179 | 0 |
| array | go | hot-scaled | 516641 | 0 | 0 | 0 | 347 | 0 |
| array | go | hot-scaled | 431500 | 0 | 0 | 0 | 336 | 0 |
| array | go | hot-scaled | 348292 | 0 | 0 | 0 | 172 | 0 |
| array | go | hot-scaled | 347249 | 0 | 0 | 0 | 171 | 0 |
| string | go | hot-scaled | 663470 | 0 | 0 | 0 | 713 | 0 |
| string | go | hot-scaled | 583137 | 0 | 0 | 0 | 648 | 0 |
| string | go | hot-scaled | 580853 | 0 | 0 | 0 | 643 | 0 |
| string | go | hot-scaled | 728794 | 0 | 0 | 0 | 717 | 0 |
| string | go | hot-scaled | 583879 | 0 | 0 | 0 | 660 | 0 |
| string | go | hot-scaled | 580457 | 0 | 0 | 0 | 638 | 0 |
| string | go | hot-scaled | 706181 | 0 | 0 | 0 | 728 | 0 |
| string | go | hot-scaled | 577677 | 0 | 0 | 0 | 659 | 0 |
| string | go | hot-scaled | 573474 | 0 | 0 | 0 | 627 | 0 |
| string | go | hot-scaled | 740271 | 0 | 0 | 0 | 823 | 0 |
| string | go | hot-scaled | 580933 | 0 | 0 | 0 | 668 | 0 |
| string | go | hot-scaled | 579831 | 0 | 0 | 0 | 638 | 0 |
| string | go | hot-scaled | 728283 | 0 | 0 | 0 | 743 | 0 |
| string | go | hot-scaled | 586298 | 0 | 0 | 0 | 671 | 0 |
| string | go | hot-scaled | 574947 | 0 | 0 | 0 | 630 | 0 |
| json | go | hot-scaled | 3637308 | 0 | 0 | 0 | 6480 | 0 |
| json | go | hot-scaled | 1752509 | 0 | 0 | 0 | 3016 | 0 |
| json | go | hot-scaled | 1793456 | 0 | 0 | 0 | 3079 | 0 |
| json | go | hot-scaled | 3361198 | 0 | 0 | 0 | 6027 | 0 |
| json | go | hot-scaled | 1767367 | 0 | 0 | 0 | 3033 | 0 |
| json | go | hot-scaled | 1778848 | 0 | 0 | 0 | 3030 | 0 |
| json | go | hot-scaled | 3577183 | 0 | 0 | 0 | 6229 | 0 |
| json | go | hot-scaled | 1782385 | 0 | 0 | 0 | 3066 | 0 |
| json | go | hot-scaled | 1756716 | 0 | 0 | 0 | 3002 | 0 |
| json | go | hot-scaled | 3322480 | 0 | 0 | 0 | 5931 | 0 |
| json | go | hot-scaled | 1807061 | 0 | 0 | 0 | 3143 | 0 |
| json | go | hot-scaled | 1770182 | 0 | 0 | 0 | 3015 | 0 |
| json | go | hot-scaled | 3885884 | 0 | 0 | 0 | 6937 | 0 |
| json | go | hot-scaled | 1734329 | 0 | 0 | 0 | 2978 | 0 |
| json | go | hot-scaled | 1813825 | 0 | 0 | 0 | 3102 | 0 |
| promises | go | hot-scaled | 759593 | 0 | 0 | 0 | 802 | 0 |
| promises | go | hot-scaled | 493152 | 0 | 0 | 0 | 486 | 0 |
| promises | go | hot-scaled | 484970 | 0 | 0 | 0 | 440 | 0 |
| promises | go | hot-scaled | 679886 | 0 | 0 | 0 | 609 | 0 |
| promises | go | hot-scaled | 482471 | 0 | 0 | 0 | 459 | 0 |
| promises | go | hot-scaled | 483518 | 0 | 0 | 0 | 445 | 0 |
| promises | go | hot-scaled | 706236 | 0 | 0 | 0 | 610 | 0 |
| promises | go | hot-scaled | 512374 | 0 | 0 | 0 | 529 | 0 |
| promises | go | hot-scaled | 486794 | 0 | 0 | 0 | 459 | 0 |
| promises | go | hot-scaled | 898972 | 0 | 0 | 0 | 1122 | 0 |
| promises | go | hot-scaled | 485888 | 0 | 0 | 0 | 410 | 0 |
| promises | go | hot-scaled | 481799 | 0 | 0 | 0 | 446 | 0 |
| promises | go | hot-scaled | 794865 | 0 | 0 | 0 | 882 | 0 |
| promises | go | hot-scaled | 511672 | 0 | 0 | 0 | 522 | 0 |
| promises | go | hot-scaled | 490416 | 0 | 0 | 0 | 466 | 0 |
