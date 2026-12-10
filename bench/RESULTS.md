# Benchmark results

- Generated: 2026-12-10T19:15:08Z
- Node: v24.22.2 (pinned v24.22.2)
- Go: go1.27.4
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
| apis | node | cold | 335034518 | 335034518 | 335034518 | 221857000 | 0 | 1 |
| apis | node | cold | 360923226 | 360923226 | 382122534 | 250944000 | 0 | 1 |
| apis | node | cold | 370499029 | 335564917 | 391974337 | 235952667 | 0 | 1 |
| apis | node | cold | 321541212 | 321541212 | 321541212 | 207433000 | 0 | 1 |
| apis | node | cold | 307093307 | 302957606 | 310766909 | 204312000 | 0 | 1 |
| apis | node | cold | 368837555 | 319185911 | 449069011 | 254700500 | 0 | 1 |
| apis | node | cold | 322667852 | 322667852 | 322667852 | 211763000 | 0 | 1 |
| apis | node | cold | 319390251 | 318980350 | 333258857 | 219776333 | 0 | 1 |
| apis | node | cold | 310032046 | 308955146 | 322628952 | 208492750 | 0 | 1 |
| apis | node | cold | 306021845 | 306021845 | 306021845 | 205621000 | 0 | 1 |
| apis | node | cold | 317682149 | 308365046 | 394310586 | 225489000 | 0 | 1 |
| apis | node | cold | 310123746 | 310123746 | 310123746 | 201165000 | 0 | 1 |
| apis | node | cold | 311126847 | 305659944 | 324435553 | 201927333 | 0 | 1 |
| apis | node | cold | 323472552 | 317054250 | 395871987 | 226643750 | 0 | 1 |
| array_methods | node | cold | 326417354 | 326417354 | 326417354 | 225802000 | 0 | 1 |
| array_methods | node | cold | 336719570 | 336136613 | 342702413 | 225408333 | 0 | 1 |
| array_methods | node | cold | 336940912 | 336940912 | 336940912 | 233730000 | 0 | 1 |
| array_methods | node | cold | 342700213 | 342700213 | 359714414 | 239913000 | 0 | 1 |
| array_methods | node | cold | 361869414 | 335004312 | 431376116 | 267804333 | 0 | 1 |
| array_methods | node | cold | 383683015 | 383683015 | 383683015 | 249974000 | 0 | 1 |
| array_methods | node | cold | 328582012 | 328582012 | 347694713 | 224996000 | 0 | 1 |
| array_methods | node | cold | 349911613 | 336930912 | 495212719 | 266807000 | 0 | 1 |
| array_methods | node | cold | 389667114 | 389667114 | 389667114 | 251416000 | 0 | 1 |
| array_methods | node | cold | 324452912 | 324452912 | 434930517 | 246252000 | 0 | 1 |
| array_methods | node | cold | 366736114 | 349567913 | 372784714 | 244770000 | 0 | 1 |
| array_methods | node | cold | 364101513 | 364101513 | 364101513 | 257558000 | 0 | 1 |
| array_methods | node | cold | 349812004 | 349812004 | 367715907 | 245531500 | 0 | 1 |
| array_methods | node | cold | 403790304 | 385481604 | 452133405 | 283981667 | 0 | 1 |
| async | node | cold | 393713004 | 393713004 | 393713004 | 274499000 | 0 | 1 |
| async | node | cold | 364395604 | 364395604 | 369189104 | 257665500 | 0 | 1 |
| async | node | cold | 371253004 | 349686604 | 375241004 | 258483333 | 0 | 1 |
| async | node | cold | 421095605 | 421095605 | 421095605 | 304620000 | 0 | 1 |
| async | node | cold | 341171203 | 341171203 | 355014304 | 245765000 | 0 | 1 |
| async | node | cold | 380142004 | 374679504 | 391076604 | 266175667 | 0 | 1 |
| async | node | cold | 358564604 | 358564604 | 358564604 | 244039000 | 0 | 1 |
| async | node | cold | 382352004 | 382352004 | 394243605 | 280393000 | 0 | 1 |
| async | node | cold | 370691113 | 359598629 | 387890604 | 255795667 | 0 | 1 |
| async | node | cold | 369135716 | 369135716 | 369135716 | 266159000 | 0 | 1 |
| async | node | cold | 366321720 | 366321720 | 393053778 | 264559000 | 0 | 1 |
| async | node | cold | 387496286 | 374389308 | 411699947 | 280629000 | 0 | 1 |
| async | node | cold | 352807564 | 352807564 | 352807564 | 245116000 | 0 | 1 |
| async | node | cold | 355587964 | 355587964 | 367186763 | 250128500 | 0 | 1 |
| async | node | cold | 374205062 | 370361263 | 423148857 | 271244333 | 0 | 1 |
| for_of | node | cold | 327439467 | 327439467 | 327439467 | 218741000 | 0 | 1 |
| for_of | node | cold | 326712967 | 310219169 | 398991560 | 231400000 | 0 | 1 |
| for_of | node | cold | 311389568 | 311389568 | 311389568 | 203537000 | 0 | 1 |
| for_of | node | cold | 315211568 | 308243169 | 320642367 | 208444333 | 0 | 1 |
| for_of | node | cold | 310602518 | 310263210 | 315981420 | 208159500 | 0 | 1 |
| for_of | node | cold | 406348154 | 406348154 | 406348154 | 266882000 | 0 | 1 |
| for_of | node | cold | 316183320 | 316183320 | 323702323 | 214806500 | 0 | 1 |
| for_of | node | cold | 315731919 | 308147117 | 328319324 | 212450333 | 0 | 1 |
| for_of | node | cold | 310040117 | 301774514 | 311873518 | 205531500 | 0 | 1 |
| for_of | node | cold | 360865936 | 360865936 | 360865936 | 244606000 | 0 | 1 |
| for_of | node | cold | 308734017 | 308734017 | 309638917 | 202871000 | 0 | 1 |
| for_of | node | cold | 307667480 | 304162315 | 314325968 | 206905333 | 0 | 1 |
| for_of | node | cold | 311219980 | 306856680 | 346669378 | 211240500 | 0 | 1 |
| for_of | node | cold | 396493774 | 396493774 | 396493774 | 291041000 | 0 | 1 |
| for_of | node | cold | 309917688 | 309917688 | 336439694 | 215609000 | 0 | 1 |
| for_of | node | cold | 311999594 | 306230995 | 313502295 | 207139000 | 0 | 1 |
| for_of | node | cold | 302418595 | 302339594 | 312515594 | 203951750 | 0 | 1 |
| generics | node | cold | 370599794 | 370599794 | 370599794 | 268403000 | 0 | 1 |
| generics | node | cold | 305980295 | 305980295 | 361123593 | 209709000 | 0 | 1 |
| generics | node | cold | 313940995 | 309512494 | 374450593 | 220613333 | 0 | 1 |
| generics | node | cold | 302869395 | 300043695 | 327997894 | 205364000 | 0 | 1 |
| generics | node | cold | 379297293 | 379297293 | 379297293 | 242164000 | 0 | 1 |
| generics | node | cold | 302691794 | 302691794 | 318696595 | 207199000 | 0 | 1 |
| generics | node | cold | 310071695 | 308294294 | 341895194 | 216729333 | 0 | 1 |
| generics | node | cold | 320824432 | 307772848 | 330315351 | 209555000 | 0 | 1 |
| generics | node | cold | 376334658 | 376334658 | 376334658 | 249036000 | 0 | 1 |
| generics | node | cold | 355965755 | 355965755 | 448956471 | 288285000 | 0 | 1 |
| generics | node | cold | 307293749 | 305171147 | 337704953 | 211231333 | 0 | 1 |
| generics | node | cold | 310885749 | 310235948 | 375727559 | 222055250 | 0 | 1 |
| generics | node | cold | 328093952 | 328093952 | 328093952 | 207773000 | 0 | 1 |
| generics | node | cold | 321094650 | 310822949 | 354177655 | 215150667 | 0 | 1 |
| generics | node | cold | 305738148 | 305728248 | 314591449 | 203736250 | 0 | 1 |
| generics | node | cold | 304882948 | 304882948 | 304882948 | 205410000 | 0 | 1 |
| generics | node | cold | 321852400 | 308846105 | 367118211 | 219696333 | 0 | 1 |
| generics | node | cold | 309681606 | 300135405 | 319038405 | 202899250 | 0 | 1 |
| microtasks | node | cold | 286439305 | 286439305 | 286439305 | 186036000 | 0 | 1 |
| microtasks | node | cold | 300013906 | 285813204 | 340717005 | 202111667 | 0 | 1 |
| microtasks | node | cold | 300269305 | 292826505 | 361629607 | 201008500 | 0 | 1 |
| microtasks | node | cold | 288598605 | 288598605 | 288598605 | 179144000 | 0 | 1 |
| microtasks | node | cold | 287740705 | 283326105 | 294194905 | 185765667 | 0 | 1 |
| microtasks | node | cold | 291432705 | 287377505 | 326182206 | 194051750 | 0 | 1 |
| microtasks | node | cold | 304140705 | 304140705 | 304140705 | 189614000 | 0 | 1 |
| microtasks | node | cold | 289430805 | 286569405 | 297087106 | 185738000 | 0 | 1 |
| microtasks | node | cold | 292472246 | 291242646 | 316326014 | 194281250 | 0 | 1 |
| microtasks | node | cold | 289876046 | 289876046 | 289876046 | 184124000 | 0 | 1 |
| microtasks | node | cold | 296358047 | 295010147 | 356369656 | 211415333 | 0 | 1 |
| microtasks | node | cold | 290691146 | 286985546 | 295611546 | 187724750 | 0 | 1 |
| microtasks | node | cold | 292849446 | 292849446 | 292849446 | 190555000 | 0 | 1 |
| microtasks | node | cold | 292182946 | 280390544 | 300500448 | 188676333 | 0 | 1 |
| microtasks | node | cold | 288521445 | 284448645 | 341961154 | 204795250 | 0 | 1 |
| modules | node | cold | 363092657 | 363092657 | 363092657 | 251500000 | 0 | 2 |
| modules | node | cold | 388290561 | 388290561 | 391330761 | 260589500 | 0 | 2 |
| modules | node | cold | 338488453 | 317140150 | 353744918 | 225698667 | 0 | 2 |
| modules | node | cold | 360894377 | 360894377 | 360894377 | 225884000 | 0 | 2 |
| modules | node | cold | 456741159 | 456741159 | 469290359 | 287743000 | 0 | 2 |
| modules | node | cold | 453333560 | 351778569 | 466361959 | 290585000 | 0 | 2 |
| modules | node | cold | 325215271 | 325215271 | 325215271 | 216632000 | 0 | 2 |
| modules | node | cold | 356002669 | 319081371 | 391911266 | 229070333 | 0 | 2 |
| modules | node | cold | 332519671 | 332519671 | 332519671 | 224604000 | 0 | 2 |
| modules | node | cold | 320121372 | 319950972 | 321304272 | 217478333 | 0 | 2 |
| modules | node | cold | 330419271 | 330187571 | 417365363 | 246419250 | 0 | 2 |
| modules | node | cold | 327968571 | 327968571 | 327968571 | 210441000 | 0 | 2 |
| modules | node | cold | 322994172 | 319994371 | 403536065 | 241346000 | 0 | 2 |
| ops | node | cold | 322699648 | 322699648 | 322699648 | 213990000 | 0 | 1 |
| ops | node | cold | 312758749 | 310049249 | 312838049 | 202095333 | 0 | 1 |
| ops | node | cold | 312776848 | 307280349 | 353224542 | 207235750 | 0 | 1 |
| ops | node | cold | 305991949 | 305991949 | 305991949 | 203898000 | 0 | 1 |
| ops | node | cold | 310931649 | 303751450 | 321984646 | 201986333 | 0 | 1 |
| ops | node | cold | 311611949 | 310809649 | 375988638 | 213165750 | 0 | 1 |
| ops | node | cold | 308317650 | 308317650 | 308317650 | 201786000 | 0 | 1 |
| ops | node | cold | 311132849 | 303451950 | 315826548 | 203368000 | 0 | 1 |
| ops | node | cold | 303978750 | 301228550 | 312932248 | 202080000 | 0 | 1 |
| ops | node | cold | 305993849 | 305993849 | 305993849 | 205524000 | 0 | 1 |
| ops | node | cold | 315758657 | 305438959 | 385985745 | 228920667 | 0 | 1 |
| ops | node | cold | 316105758 | 316105758 | 316105758 | 200579000 | 0 | 1 |
| ops | node | cold | 325967856 | 323493156 | 327661756 | 209721000 | 0 | 1 |
| ops | node | cold | 309257159 | 303291559 | 646517313 | 285253500 | 0 | 1 |
| promises | node | cold | 404472545 | 404472545 | 404472545 | 197442000 | 0 | 1 |
| promises | node | cold | 293413461 | 293413461 | 300815359 | 192963500 | 0 | 1 |
| promises | node | cold | 314469858 | 296330160 | 336898155 | 213170667 | 0 | 1 |
| promises | node | cold | 395082647 | 301388659 | 567418624 | 295307000 | 0 | 1 |
| promises | node | cold | 301518060 | 301518060 | 301518060 | 190793000 | 0 | 1 |
| promises | node | cold | 412455550 | 293870894 | 412749051 | 243387333 | 0 | 1 |
| promises | node | cold | 419903053 | 419903053 | 419903053 | 298982000 | 0 | 1 |
| promises | node | cold | 457446967 | 457446967 | 467931671 | 287345000 | 0 | 1 |
| promises | node | cold | 386065941 | 336229222 | 410089449 | 244393000 | 0 | 1 |
| promises | node | cold | 335593923 | 335593923 | 335593923 | 217773000 | 0 | 1 |
| promises | node | cold | 301228609 | 301228609 | 308100413 | 189734000 | 0 | 1 |
| promises | node | cold | 318587516 | 313682314 | 343763626 | 209138000 | 0 | 1 |
| promises | node | cold | 297245509 | 296605608 | 419718253 | 218869500 | 0 | 1 |
| promises | node | cold | 323562918 | 323562918 | 323562918 | 205937000 | 0 | 1 |
| promises | node | cold | 336413099 | 317571155 | 393562998 | 226031667 | 0 | 1 |
| string_methods | node | cold | 398692809 | 398692809 | 398692809 | 288460000 | 0 | 1 |
| string_methods | node | cold | 309856708 | 309856708 | 356937308 | 230381500 | 0 | 1 |
| string_methods | node | cold | 316484808 | 302117007 | 340969409 | 213304333 | 0 | 1 |
| string_methods | node | cold | 306326807 | 306156708 | 374788209 | 218445000 | 0 | 1 |
| string_methods | node | cold | 404356910 | 404356910 | 404356910 | 282800000 | 0 | 1 |
| string_methods | node | cold | 307201308 | 307201308 | 318920708 | 206996000 | 0 | 1 |
| string_methods | node | cold | 325586308 | 315449508 | 325774807 | 214580000 | 0 | 1 |
| string_methods | node | cold | 323203007 | 307604808 | 350948508 | 218500750 | 0 | 1 |
| string_methods | node | cold | 404302210 | 404302210 | 404302210 | 241924000 | 0 | 1 |
| string_methods | node | cold | 310087307 | 310087307 | 362423609 | 230745000 | 0 | 1 |
| string_methods | node | cold | 323034809 | 317597813 | 340466915 | 213504000 | 0 | 1 |
| string_methods | node | cold | 311436213 | 309577014 | 410461417 | 230240500 | 0 | 1 |
| string_methods | node | cold | 332251515 | 332251515 | 332251515 | 209910000 | 0 | 1 |
| string_methods | node | cold | 334373614 | 310566213 | 342109415 | 213744333 | 0 | 1 |
| string_methods | node | cold | 313922214 | 311915613 | 322904413 | 210002500 | 0 | 1 |
| string_methods | node | cold | 309830413 | 309830413 | 309830413 | 206156000 | 0 | 1 |
| string_methods | node | cold | 321197713 | 316631314 | 379740216 | 229072667 | 0 | 1 |
| switch | node | cold | 306650713 | 306650713 | 306650713 | 195933000 | 0 | 1 |
| switch | node | cold | 292562912 | 279974312 | 306951213 | 189555333 | 0 | 1 |
| switch | node | cold | 299552808 | 292696412 | 367768178 | 213140500 | 0 | 1 |
| switch | node | cold | 291177782 | 291177782 | 291177782 | 181362000 | 0 | 1 |
| switch | node | cold | 290218482 | 287300083 | 297229382 | 190489000 | 0 | 1 |
| switch | node | cold | 292339083 | 288621383 | 294164482 | 187665750 | 0 | 1 |
| switch | node | cold | 296041482 | 296041482 | 296041482 | 187472000 | 0 | 1 |
| switch | node | cold | 303622982 | 293337982 | 362938578 | 210716333 | 0 | 1 |
| switch | node | cold | 294952682 | 290356383 | 313184381 | 193904250 | 0 | 1 |
| switch | node | cold | 320855281 | 320855281 | 320855281 | 213486000 | 0 | 1 |
| switch | node | cold | 293933582 | 293881483 | 294988482 | 188559000 | 0 | 1 |
| switch | node | cold | 295185082 | 288405583 | 354897179 | 197720000 | 0 | 1 |
| switch | node | cold | 310525882 | 310525882 | 310525882 | 205685000 | 0 | 1 |
| switch | node | cold | 297401101 | 295497700 | 301505801 | 192408667 | 0 | 1 |
| switch | node | cold | 288762101 | 283139201 | 376015401 | 202332750 | 0 | 1 |
| throws | node | cold | 284366101 | 284366101 | 284366101 | 177393000 | 0 | 1 |
| throws | node | cold | 287425601 | 286315401 | 300426601 | 176931667 | 0 | 1 |
| throws | node | cold | 291246502 | 281240901 | 389507101 | 189508750 | 0 | 1 |
| throws | node | cold | 377202802 | 377202802 | 377202802 | 251350000 | 0 | 1 |
| throws | node | cold | 384275101 | 384275101 | 443565502 | 259058500 | 0 | 1 |
| throws | node | cold | 299540101 | 288528901 | 464906002 | 223128000 | 0 | 1 |
| throws | node | cold | 298035901 | 298035901 | 298035901 | 183742000 | 0 | 1 |
| throws | node | cold | 294401001 | 292005401 | 307458502 | 184630333 | 0 | 1 |
| throws | node | cold | 297443202 | 290077101 | 339673201 | 199010500 | 0 | 1 |
| throws | node | cold | 289938401 | 289938401 | 289938401 | 177571000 | 0 | 1 |
| throws | node | cold | 293448901 | 283566101 | 331336401 | 180907333 | 0 | 1 |
| throws | node | cold | 282104501 | 281291201 | 304393101 | 181391000 | 0 | 1 |
| throws | node | cold | 325692901 | 325692901 | 325692901 | 197711000 | 0 | 1 |
| throws | node | cold | 292895601 | 292303701 | 307429702 | 183707333 | 0 | 1 |
| throws | node | cold | 287590401 | 285827501 | 289963601 | 177835250 | 0 | 1 |
| try_catch | node | cold | 319326301 | 319326301 | 319326301 | 213356000 | 0 | 1 |
| try_catch | node | cold | 325902102 | 320159302 | 394174201 | 239344000 | 0 | 1 |
| try_catch | node | cold | 320841701 | 320841701 | 320841701 | 219694000 | 0 | 1 |
| try_catch | node | cold | 317815504 | 315680101 | 327166604 | 213486667 | 0 | 1 |
| try_catch | node | cold | 326519504 | 317155604 | 352077104 | 221494000 | 0 | 1 |
| try_catch | node | cold | 387810305 | 387810305 | 387810305 | 278463000 | 0 | 1 |
| try_catch | node | cold | 313256104 | 313256104 | 320755104 | 214457000 | 0 | 1 |
| try_catch | node | cold | 317614304 | 315660504 | 332431405 | 214689667 | 0 | 1 |
| try_catch | node | cold | 319758004 | 318830204 | 324025404 | 217886250 | 0 | 1 |
| try_catch | node | cold | 380093105 | 380093105 | 380093105 | 265301000 | 0 | 1 |
| try_catch | node | cold | 316682504 | 316682504 | 351113105 | 226290500 | 0 | 1 |
| try_catch | node | cold | 465588106 | 324864104 | 476130906 | 290640000 | 0 | 1 |
| try_catch | node | cold | 371342205 | 371342205 | 371342205 | 256105000 | 0 | 1 |
| try_catch | node | cold | 360458905 | 360458905 | 360655206 | 250775000 | 0 | 1 |
| try_catch | node | cold | 337967606 | 331560105 | 355383205 | 220230000 | 0 | 1 |
| type_erasure | node | cold | 362513705 | 362513705 | 362513705 | 251940000 | 0 | 1 |
| type_erasure | node | cold | 354107706 | 354107706 | 367736205 | 238140000 | 0 | 1 |
| type_erasure | node | cold | 318082105 | 316671605 | 325239305 | 209901333 | 0 | 1 |
| type_erasure | node | cold | 345167906 | 344077106 | 432011806 | 248083250 | 0 | 1 |
| type_erasure | node | cold | 323345305 | 323345305 | 323345305 | 214493000 | 0 | 1 |
| type_erasure | node | cold | 348067005 | 325930105 | 352719305 | 235398000 | 0 | 1 |
| type_erasure | node | cold | 332896705 | 332896705 | 332896705 | 223198000 | 0 | 1 |
| type_erasure | node | cold | 336480405 | 334964605 | 402650406 | 246203000 | 0 | 1 |
| type_erasure | node | cold | 315798005 | 315798005 | 315798005 | 206631000 | 0 | 1 |
| type_erasure | node | cold | 340185706 | 320041706 | 345195906 | 219129667 | 0 | 1 |
| type_erasure | node | cold | 320585006 | 320585006 | 320585006 | 211396000 | 0 | 1 |
| type_erasure | node | cold | 344180606 | 314836705 | 399848107 | 228135000 | 0 | 1 |
| utilities | node | cold | 361800507 | 361800507 | 361800507 | 247344000 | 0 | 1 |
| utilities | node | cold | 359019907 | 359019907 | 375628206 | 257017500 | 0 | 1 |
| utilities | node | cold | 347722006 | 341536106 | 397240407 | 249381333 | 0 | 1 |
| utilities | node | cold | 333255706 | 333255706 | 333255706 | 232093000 | 0 | 1 |
| utilities | node | cold | 368382906 | 368382906 | 393180007 | 247996000 | 0 | 1 |
| utilities | node | cold | 348722606 | 340326806 | 362209606 | 236727667 | 0 | 1 |
| utilities | node | cold | 333579306 | 333579306 | 333579306 | 231804000 | 0 | 1 |
| utilities | node | cold | 360921305 | 360921305 | 410878908 | 255748000 | 0 | 1 |
| utilities | node | cold | 360589503 | 338624403 | 378259704 | 243818667 | 0 | 1 |
| utilities | node | cold | 331763603 | 331763603 | 331763603 | 225853000 | 0 | 1 |
| utilities | node | cold | 338022103 | 335013003 | 354468303 | 239209000 | 0 | 1 |
| utilities | node | cold | 354654203 | 354654203 | 354654203 | 239868000 | 0 | 1 |
| utilities | node | cold | 339535903 | 339535903 | 378826903 | 253820000 | 0 | 1 |
| utilities | node | cold | 465601504 | 349890303 | 493009505 | 294108667 | 0 | 1 |
| scaled-fib-1 | node | cold | 320286603 | 320286603 | 320286603 | 216207000 | 0 | 1 |
| scaled-fib-1 | node | cold | 322200403 | 317631402 | 325333803 | 213581667 | 0 | 1 |
| scaled-fib-1 | node | cold | 319476203 | 315663503 | 391976103 | 225377500 | 0 | 1 |
| scaled-fib-1 | node | cold | 323131303 | 323131303 | 323131303 | 213551000 | 0 | 1 |
| scaled-fib-1 | node | cold | 322088202 | 319006302 | 356619203 | 224103333 | 0 | 1 |
| scaled-fib-1 | node | cold | 313373702 | 312159403 | 334204602 | 213265000 | 0 | 1 |
| scaled-fib-1 | node | cold | 334044102 | 334044102 | 334044102 | 217301000 | 0 | 1 |
| scaled-fib-1 | node | cold | 314779502 | 314779502 | 380377903 | 217388000 | 0 | 1 |
| scaled-fib-1 | node | cold | 316438703 | 315970502 | 318646502 | 212807000 | 0 | 1 |
| scaled-fib-1 | node | cold | 317560503 | 313875102 | 333437403 | 216889500 | 0 | 1 |
| scaled-fib-1 | node | cold | 376772802 | 376772802 | 376772802 | 268409000 | 0 | 1 |
| scaled-fib-1 | node | cold | 324365802 | 324365802 | 348420402 | 216289500 | 0 | 1 |
| scaled-fib-1 | node | cold | 335312603 | 319892802 | 373599403 | 231792000 | 0 | 1 |
| scaled-fib-1 | node | cold | 319280102 | 319280102 | 319280102 | 211157000 | 0 | 1 |
| scaled-fib-1 | node | cold | 315302102 | 310933502 | 321661903 | 211882000 | 0 | 1 |
| scaled-fib-1 | node | cold | 320432402 | 312330902 | 376563502 | 228381250 | 0 | 1 |
| scaled-fib-500 | node | cold | 353586003 | 353586003 | 353586003 | 243541000 | 0 | 1 |
| scaled-fib-500 | node | cold | 349003703 | 349003703 | 379028802 | 260125000 | 0 | 1 |
| scaled-fib-500 | node | cold | 357836202 | 347741802 | 420176803 | 264689333 | 0 | 1 |
| scaled-fib-500 | node | cold | 356387502 | 356387502 | 356387502 | 243571000 | 0 | 1 |
| scaled-fib-500 | node | cold | 361236502 | 361236502 | 380149503 | 265605000 | 0 | 1 |
| scaled-fib-500 | node | cold | 347828702 | 342253402 | 361079003 | 246674667 | 0 | 1 |
| scaled-fib-500 | node | cold | 346022902 | 346022902 | 346022902 | 245116000 | 0 | 1 |
| scaled-fib-500 | node | cold | 355883803 | 355883803 | 415360102 | 280758000 | 0 | 1 |
| scaled-fib-500 | node | cold | 474683405 | 394290903 | 477364504 | 332121333 | 0 | 1 |
| scaled-fib-500 | node | cold | 480069205 | 480069205 | 480069205 | 355918000 | 0 | 1 |
| scaled-fib-500 | node | cold | 405201304 | 405201304 | 481891904 | 306823000 | 0 | 1 |
| scaled-fib-500 | node | cold | 376733504 | 349426203 | 400950104 | 259003667 | 0 | 1 |
| scaled-fib-500 | node | cold | 352436403 | 352436403 | 352436403 | 243808000 | 0 | 1 |
| scaled-fib-500 | node | cold | 354369104 | 354369104 | 355319303 | 251144000 | 0 | 1 |
| scaled-fib-500 | node | cold | 350597803 | 345997604 | 372818003 | 251247000 | 0 | 1 |
| scaled-array-1 | node | cold | 404735304 | 404735304 | 404735304 | 300407000 | 0 | 1 |
| scaled-array-1 | node | cold | 358913304 | 358913304 | 377351803 | 244689500 | 0 | 1 |
| scaled-array-1 | node | cold | 315582903 | 310834703 | 328326804 | 213404000 | 0 | 1 |
| scaled-array-1 | node | cold | 316526587 | 312703589 | 349638603 | 218493750 | 0 | 1 |
| scaled-array-1 | node | cold | 414498382 | 414498382 | 414498382 | 294406000 | 0 | 1 |
| scaled-array-1 | node | cold | 318166087 | 318166087 | 320860987 | 212313500 | 0 | 1 |
| scaled-array-1 | node | cold | 324086187 | 317855687 | 335493585 | 213899667 | 0 | 1 |
| scaled-array-1 | node | cold | 311550687 | 311223987 | 327341286 | 213907000 | 0 | 1 |
| scaled-array-1 | node | cold | 387938384 | 387938384 | 387938384 | 269295000 | 0 | 1 |
| scaled-array-1 | node | cold | 313630587 | 313630587 | 314724687 | 210778000 | 0 | 1 |
| scaled-array-1 | node | cold | 320926786 | 319543786 | 324450787 | 211158667 | 0 | 1 |
| scaled-array-1 | node | cold | 318526887 | 313276087 | 351952285 | 215898750 | 0 | 1 |
| scaled-array-1 | node | cold | 380909684 | 380909684 | 380909684 | 240694000 | 0 | 1 |
| scaled-array-1 | node | cold | 317523886 | 317523886 | 319082586 | 211304000 | 0 | 1 |
| scaled-array-1 | node | cold | 317135086 | 311201386 | 330282085 | 216787333 | 0 | 1 |
| scaled-array-1 | node | cold | 314417785 | 312554886 | 335603085 | 213411250 | 0 | 1 |
| scaled-array-1 | node | cold | 393077982 | 393077982 | 393077982 | 251376000 | 0 | 1 |
| scaled-array-1 | node | cold | 322503486 | 322503486 | 341101384 | 218699500 | 0 | 1 |
| scaled-array-1 | node | cold | 334527685 | 323157686 | 341286484 | 215377000 | 0 | 1 |
| scaled-array-1 | node | cold | 323735985 | 321505785 | 398626182 | 237743750 | 0 | 1 |
| scaled-array-500 | node | cold | 310821386 | 310821386 | 310821386 | 209352000 | 0 | 1 |
| scaled-array-500 | node | cold | 318831586 | 313717886 | 324622485 | 210012333 | 0 | 1 |
| scaled-array-500 | node | cold | 316088291 | 314186386 | 322809399 | 212727500 | 0 | 1 |
| scaled-array-500 | node | cold | 314193999 | 314193999 | 314193999 | 209595000 | 0 | 1 |
| scaled-array-500 | node | cold | 318945299 | 307903299 | 399747699 | 238748333 | 0 | 1 |
| scaled-array-500 | node | cold | 331058099 | 331058099 | 331058099 | 218273000 | 0 | 1 |
| scaled-array-500 | node | cold | 428020499 | 334632699 | 430081199 | 273093000 | 0 | 1 |
| scaled-array-500 | node | cold | 357057499 | 357057499 | 357057499 | 214948000 | 0 | 1 |
| scaled-array-500 | node | cold | 336768599 | 336768599 | 398271699 | 242344000 | 0 | 1 |
| scaled-array-500 | node | cold | 321558599 | 314127199 | 323589999 | 214253333 | 0 | 1 |
| scaled-array-500 | node | cold | 315606700 | 310067899 | 346134199 | 218204750 | 0 | 1 |
| scaled-array-500 | node | cold | 317419499 | 317419499 | 317419499 | 214090000 | 0 | 1 |
| scaled-array-500 | node | cold | 322671801 | 313984999 | 369771699 | 221467000 | 0 | 1 |
| scaled-string-1 | node | cold | 305527801 | 305527801 | 305527801 | 201237000 | 0 | 1 |
| scaled-string-1 | node | cold | 312687601 | 307900201 | 315937501 | 202222333 | 0 | 1 |
| scaled-string-1 | node | cold | 308040001 | 307740302 | 324563201 | 201852250 | 0 | 1 |
| scaled-string-1 | node | cold | 368612101 | 368612101 | 368612101 | 241420000 | 0 | 1 |
| scaled-string-1 | node | cold | 308617401 | 308617401 | 340825001 | 214189500 | 0 | 1 |
| scaled-string-1 | node | cold | 340155601 | 306970201 | 355374302 | 218574667 | 0 | 1 |
| scaled-string-1 | node | cold | 366356901 | 366356901 | 366356901 | 258290000 | 0 | 1 |
| scaled-string-1 | node | cold | 307103101 | 307103101 | 341316301 | 212651500 | 0 | 1 |
| scaled-string-1 | node | cold | 328349901 | 313621701 | 362877602 | 218217333 | 0 | 1 |
| scaled-string-1 | node | cold | 303170001 | 303170001 | 303170001 | 199520000 | 0 | 1 |
| scaled-string-1 | node | cold | 312040701 | 311396901 | 317383201 | 206487333 | 0 | 1 |
| scaled-string-1 | node | cold | 313161602 | 311610601 | 409192901 | 236558750 | 0 | 1 |
| scaled-string-1 | node | cold | 300487102 | 300487102 | 300487102 | 200301000 | 0 | 1 |
| scaled-string-1 | node | cold | 307134301 | 304930001 | 312732701 | 202603667 | 0 | 1 |
| scaled-string-1 | node | cold | 306976201 | 303139801 | 315579201 | 204396500 | 0 | 1 |
| scaled-string-500 | node | cold | 306117901 | 306117901 | 306117901 | 202861000 | 0 | 1 |
| scaled-string-500 | node | cold | 384009202 | 330962001 | 404602701 | 243551667 | 0 | 1 |
| scaled-string-500 | node | cold | 398918202 | 398918202 | 398918202 | 250816000 | 0 | 1 |
| scaled-string-500 | node | cold | 462371401 | 462371401 | 507009002 | 298059500 | 0 | 1 |
| scaled-string-500 | node | cold | 525534202 | 524657802 | 972126804 | 459570667 | 0 | 1 |
| scaled-string-500 | node | cold | 714835003 | 714835003 | 714835003 | 493840000 | 0 | 1 |
| scaled-string-500 | node | cold | 379714602 | 379714602 | 506865802 | 260543000 | 0 | 1 |
| scaled-string-500 | node | cold | 333823201 | 306441301 | 364654602 | 220054333 | 0 | 1 |
| scaled-string-500 | node | cold | 300791701 | 300791701 | 300791701 | 202040000 | 0 | 1 |
| scaled-string-500 | node | cold | 304227702 | 303279501 | 316918001 | 206600667 | 0 | 1 |
| scaled-string-500 | node | cold | 307307202 | 303262401 | 308119101 | 203444750 | 0 | 1 |
| scaled-string-500 | node | cold | 311836602 | 311836602 | 311836602 | 203575000 | 0 | 1 |
| scaled-string-500 | node | cold | 315009002 | 311701401 | 381605601 | 223434667 | 0 | 1 |
| scaled-json-1 | node | cold | 311402201 | 311402201 | 311402201 | 206653000 | 0 | 1 |
| scaled-json-1 | node | cold | 312253002 | 311220602 | 334488001 | 208843333 | 0 | 1 |
| scaled-json-1 | node | cold | 316419102 | 311053301 | 372657102 | 224505500 | 0 | 1 |
| scaled-json-1 | node | cold | 317504501 | 317504501 | 317504501 | 212889000 | 0 | 1 |
| scaled-json-1 | node | cold | 319947802 | 315324602 | 324041201 | 213730000 | 0 | 1 |
| scaled-json-1 | node | cold | 308627702 | 307764301 | 320144601 | 207406250 | 0 | 1 |
| scaled-json-1 | node | cold | 328539902 | 328539902 | 328539902 | 223420000 | 0 | 1 |
| scaled-json-1 | node | cold | 391279402 | 382641902 | 620153003 | 333309000 | 0 | 1 |
| scaled-json-1 | node | cold | 322098802 | 322098802 | 322098802 | 211527000 | 0 | 1 |
| scaled-json-1 | node | cold | 317585502 | 314363502 | 319085201 | 208464667 | 0 | 1 |
| scaled-json-1 | node | cold | 321158301 | 312754402 | 380881802 | 218563250 | 0 | 1 |
| scaled-json-1 | node | cold | 315353302 | 315353302 | 315353302 | 211176000 | 0 | 1 |
| scaled-json-1 | node | cold | 314581202 | 309734501 | 322497102 | 209051333 | 0 | 1 |
| scaled-json-1 | node | cold | 331481202 | 319530101 | 342903602 | 217058500 | 0 | 1 |
| scaled-json-500 | node | cold | 361372002 | 361372002 | 361372002 | 228585000 | 0 | 1 |
| scaled-json-500 | node | cold | 329787602 | 329787602 | 358725702 | 230471000 | 0 | 1 |
| scaled-json-500 | node | cold | 311996802 | 311773002 | 316112901 | 210219667 | 0 | 1 |
| scaled-json-500 | node | cold | 316206902 | 309999602 | 363887802 | 219862750 | 0 | 1 |
| scaled-json-500 | node | cold | 344121602 | 344121602 | 344121602 | 208018000 | 0 | 1 |
| scaled-json-500 | node | cold | 310848302 | 310848302 | 315340901 | 209761000 | 0 | 1 |
| scaled-json-500 | node | cold | 328961901 | 320034702 | 337781002 | 219302333 | 0 | 1 |
| scaled-json-500 | node | cold | 419728802 | 310695602 | 626251802 | 283728500 | 0 | 1 |
| scaled-json-500 | node | cold | 315656501 | 315656501 | 315656501 | 212209000 | 0 | 1 |
| scaled-json-500 | node | cold | 317364902 | 311486201 | 324235102 | 211037000 | 0 | 1 |
| scaled-json-500 | node | cold | 317329002 | 313723901 | 346610601 | 213072000 | 0 | 1 |
| scaled-json-500 | node | cold | 488489703 | 488489703 | 488489703 | 332204000 | 0 | 1 |
| scaled-json-500 | node | cold | 406283801 | 406283801 | 420732002 | 284969500 | 0 | 1 |
| scaled-json-500 | node | cold | 428937302 | 397936402 | 433567702 | 283882667 | 0 | 1 |
| scaled-json-500 | node | cold | 437007202 | 437007202 | 437007202 | 298844000 | 0 | 1 |
| scaled-json-500 | node | cold | 471829501 | 471829501 | 494835002 | 314757000 | 0 | 1 |
| scaled-json-500 | node | cold | 348387301 | 313308101 | 367107502 | 230564333 | 0 | 1 |
| scaled-promises-1 | node | cold | 317083401 | 317083401 | 317083401 | 211007000 | 0 | 1 |
| scaled-promises-1 | node | cold | 330791401 | 317525702 | 344739701 | 225563000 | 0 | 1 |
| scaled-promises-1 | node | cold | 325318701 | 313362901 | 377928601 | 227812500 | 0 | 1 |
| scaled-promises-1 | node | cold | 320249501 | 320249501 | 320249501 | 215942000 | 0 | 1 |
| scaled-promises-1 | node | cold | 324305601 | 312044301 | 331452502 | 218613667 | 0 | 1 |
| scaled-promises-1 | node | cold | 319110501 | 315988901 | 424724801 | 240858250 | 0 | 1 |
| scaled-promises-1 | node | cold | 320309901 | 320309901 | 320309901 | 217847000 | 0 | 1 |
| scaled-promises-1 | node | cold | 322843493 | 319601391 | 330541301 | 215409667 | 0 | 1 |
| scaled-promises-1 | node | cold | 330100091 | 313506390 | 344800690 | 224830000 | 0 | 1 |
| scaled-promises-1 | node | cold | 381685588 | 381685588 | 381685588 | 245548000 | 0 | 1 |
| scaled-promises-1 | node | cold | 307768391 | 307768391 | 326599291 | 214259000 | 0 | 1 |
| scaled-promises-1 | node | cold | 328291490 | 327734090 | 335693390 | 217167000 | 0 | 1 |
| scaled-promises-1 | node | cold | 320354491 | 320169090 | 358111990 | 226580750 | 0 | 1 |
| scaled-promises-1 | node | cold | 335561990 | 335561990 | 335561990 | 213835000 | 0 | 1 |
| scaled-promises-1 | node | cold | 315371791 | 315371791 | 324066090 | 212069500 | 0 | 1 |
| scaled-promises-1 | node | cold | 318862791 | 318301491 | 328355790 | 218186667 | 0 | 1 |
| scaled-promises-1 | node | cold | 330024490 | 327160790 | 378919995 | 243437750 | 0 | 1 |
| scaled-promises-500 | node | cold | 342691195 | 342691195 | 342691195 | 227834000 | 0 | 1 |
| scaled-promises-500 | node | cold | 333308696 | 333308696 | 342265196 | 233958000 | 0 | 1 |
| scaled-promises-500 | node | cold | 326828296 | 321757295 | 342691396 | 226249667 | 0 | 1 |
| scaled-promises-500 | node | cold | 336344296 | 321071296 | 368660295 | 228266750 | 0 | 1 |
| scaled-promises-500 | node | cold | 315209096 | 315209096 | 315209096 | 210172000 | 0 | 1 |
| scaled-promises-500 | node | cold | 315011896 | 314996796 | 328750396 | 215167333 | 0 | 1 |
| scaled-promises-500 | node | cold | 339069895 | 321711495 | 404847895 | 243064500 | 0 | 1 |
| scaled-promises-500 | node | cold | 389908295 | 389908295 | 389908295 | 283220000 | 0 | 1 |
| scaled-promises-500 | node | cold | 317659196 | 317659196 | 330036596 | 220692000 | 0 | 1 |
| scaled-promises-500 | node | cold | 319042696 | 317250997 | 321139898 | 212425000 | 0 | 1 |
| scaled-promises-500 | node | cold | 318784797 | 314072298 | 335276598 | 216901250 | 0 | 1 |
| scaled-promises-500 | node | cold | 391429197 | 391429197 | 391429197 | 283270000 | 0 | 1 |
| scaled-promises-500 | node | cold | 317147897 | 317147897 | 455129897 | 262887500 | 0 | 1 |
| scaled-promises-500 | node | cold | 474211397 | 460133996 | 506621496 | 320816000 | 0 | 1 |
| scaled-promises-500 | node | cold | 495742696 | 495742696 | 495742696 | 351460000 | 0 | 1 |
| scaled-promises-500 | node | cold | 336752398 | 336752398 | 417667097 | 255358500 | 0 | 1 |
| scaled-promises-500 | node | cold | 315229598 | 310414798 | 334077997 | 214287000 | 0 | 1 |
| scaled-promises-500 | node | cold | 317750397 | 313296598 | 329528497 | 215881000 | 0 | 1 |
| apis | go | cold | 4052100 | 4052100 | 4052100 | 0 | 0 | 0 |
| apis | go | cold | 3537600 | 3239100 | 4166800 | 0 | 0 | 0 |
| apis | go | cold | 3395600 | 3082500 | 4461500 | 0 | 0 | 0 |
| apis | go | cold | 3100000 | 3100000 | 3100000 | 0 | 0 | 0 |
| apis | go | cold | 3044200 | 2798700 | 3610000 | 0 | 0 | 0 |
| apis | go | cold | 3255600 | 2965800 | 3770500 | 0 | 0 | 0 |
| apis | go | cold | 3502500 | 3502500 | 3502500 | 0 | 0 | 0 |
| apis | go | cold | 3334400 | 3053900 | 3737400 | 0 | 0 | 0 |
| apis | go | cold | 3199200 | 2920600 | 4193300 | 0 | 0 | 0 |
| apis | go | cold | 3247500 | 3247500 | 3247500 | 0 | 0 | 0 |
| apis | go | cold | 3022700 | 2761100 | 3438600 | 0 | 0 | 0 |
| apis | go | cold | 3057500 | 2808300 | 3796100 | 0 | 0 | 0 |
| apis | go | cold | 3224600 | 3224600 | 3224600 | 0 | 0 | 0 |
| apis | go | cold | 3027600 | 2790400 | 3443300 | 0 | 0 | 0 |
| apis | go | cold | 3126300 | 2825100 | 4462300 | 0 | 0 | 0 |
| array_methods | go | cold | 3748500 | 3748500 | 3748500 | 0 | 0 | 0 |
| array_methods | go | cold | 3138000 | 2950200 | 3478400 | 0 | 0 | 0 |
| array_methods | go | cold | 3554499 | 3122000 | 4200400 | 0 | 0 | 0 |
| array_methods | go | cold | 4566800 | 4566800 | 4566800 | 0 | 0 | 0 |
| array_methods | go | cold | 3597200 | 3322700 | 4120100 | 0 | 0 | 0 |
| array_methods | go | cold | 3428800 | 3035900 | 4711400 | 0 | 0 | 0 |
| array_methods | go | cold | 3380200 | 3380200 | 3380200 | 0 | 0 | 0 |
| array_methods | go | cold | 3121900 | 2945100 | 3794100 | 0 | 0 | 0 |
| array_methods | go | cold | 3225600 | 2960000 | 3810000 | 0 | 0 | 0 |
| array_methods | go | cold | 3652700 | 3652700 | 3652700 | 0 | 0 | 0 |
| array_methods | go | cold | 3549400 | 3256500 | 4102100 | 0 | 0 | 0 |
| array_methods | go | cold | 3665800 | 3231200 | 4795500 | 0 | 0 | 0 |
| array_methods | go | cold | 3978400 | 3978400 | 3978400 | 0 | 0 | 0 |
| array_methods | go | cold | 3633700 | 3236500 | 4549600 | 0 | 0 | 0 |
| array_methods | go | cold | 3380700 | 3076900 | 3981500 | 0 | 0 | 0 |
| async | go | cold | 3822900 | 3822900 | 3822900 | 0 | 0 | 0 |
| async | go | cold | 3736900 | 3480600 | 4259500 | 0 | 0 | 0 |
| async | go | cold | 3978900 | 3255600 | 5084000 | 0 | 0 | 0 |
| async | go | cold | 4565000 | 4565000 | 4565000 | 0 | 0 | 0 |
| async | go | cold | 3815300 | 3431700 | 4719800 | 0 | 0 | 0 |
| async | go | cold | 3737400 | 3391400 | 4258800 | 0 | 0 | 0 |
| async | go | cold | 4259100 | 4259100 | 4259100 | 0 | 0 | 0 |
| async | go | cold | 3860600 | 3582000 | 4259900 | 0 | 0 | 0 |
| async | go | cold | 3703400 | 3225700 | 4915200 | 0 | 0 | 0 |
| async | go | cold | 5058600 | 5058600 | 5058600 | 0 | 0 | 0 |
| async | go | cold | 3837500 | 3405300 | 5701300 | 0 | 0 | 0 |
| async | go | cold | 3584800 | 3238400 | 4137600 | 0 | 0 | 0 |
| async | go | cold | 3445300 | 3445300 | 3445300 | 0 | 0 | 0 |
| async | go | cold | 3435100 | 3203300 | 3822600 | 0 | 0 | 0 |
| async | go | cold | 3818800 | 3383300 | 4982700 | 0 | 0 | 0 |
| for_of | go | cold | 3525700 | 3525700 | 3525700 | 0 | 0 | 0 |
| for_of | go | cold | 3435900 | 3134500 | 4105100 | 0 | 0 | 0 |
| for_of | go | cold | 3438100 | 3109500 | 4071200 | 0 | 0 | 0 |
| for_of | go | cold | 4046400 | 4046400 | 4046400 | 0 | 0 | 0 |
| for_of | go | cold | 3746100 | 3229400 | 4589900 | 0 | 0 | 0 |
| for_of | go | cold | 3408200 | 3082100 | 4756600 | 0 | 0 | 0 |
| for_of | go | cold | 3557800 | 3557800 | 3557800 | 0 | 0 | 0 |
| for_of | go | cold | 3513500 | 3157600 | 4282800 | 0 | 0 | 0 |
| for_of | go | cold | 3223900 | 3009700 | 3750600 | 0 | 0 | 0 |
| for_of | go | cold | 3704800 | 3704800 | 3704800 | 0 | 0 | 0 |
| for_of | go | cold | 3311900 | 3008700 | 3807500 | 0 | 0 | 0 |
| for_of | go | cold | 3679200 | 3356400 | 4488800 | 0 | 0 | 0 |
| for_of | go | cold | 4347300 | 4347300 | 4347300 | 0 | 0 | 0 |
| for_of | go | cold | 3370100 | 3080000 | 3971600 | 0 | 0 | 0 |
| for_of | go | cold | 3323200 | 3023300 | 3905500 | 0 | 0 | 0 |
| generics | go | cold | 3064700 | 3064700 | 3064700 | 0 | 0 | 0 |
| generics | go | cold | 3018700 | 2795700 | 3542100 | 0 | 0 | 0 |
| generics | go | cold | 3263600 | 2875100 | 3951200 | 0 | 0 | 0 |
| generics | go | cold | 5074500 | 5074500 | 5074500 | 0 | 0 | 0 |
| generics | go | cold | 3346600 | 3017400 | 4654100 | 0 | 0 | 0 |
| generics | go | cold | 3139200 | 2883000 | 3719600 | 0 | 0 | 0 |
| generics | go | cold | 3119400 | 3119400 | 3119400 | 0 | 0 | 0 |
| generics | go | cold | 3015500 | 2830300 | 3458500 | 0 | 0 | 0 |
| generics | go | cold | 3368100 | 3054500 | 3990500 | 0 | 0 | 0 |
| generics | go | cold | 3472200 | 3472200 | 3472200 | 0 | 0 | 0 |
| generics | go | cold | 3881600 | 2966700 | 4739200 | 0 | 0 | 0 |
| generics | go | cold | 3014100 | 2778500 | 3540800 | 0 | 0 | 0 |
| generics | go | cold | 3136300 | 2827800 | 3666200 | 0 | 0 | 0 |
| generics | go | cold | 3152900 | 3152900 | 3152900 | 0 | 0 | 0 |
| generics | go | cold | 2952800 | 2708800 | 3351000 | 0 | 0 | 0 |
| generics | go | cold | 3290500 | 2966600 | 4303600 | 0 | 0 | 0 |
| microtasks | go | cold | 3159000 | 3159000 | 3159000 | 0 | 0 | 0 |
| microtasks | go | cold | 3268000 | 2898900 | 3677200 | 0 | 0 | 0 |
| microtasks | go | cold | 3149900 | 2801300 | 3710700 | 0 | 0 | 0 |
| microtasks | go | cold | 3399900 | 3399900 | 3399900 | 0 | 0 | 0 |
| microtasks | go | cold | 2980900 | 2781700 | 3466000 | 0 | 0 | 0 |
| microtasks | go | cold | 3291700 | 2947500 | 4202700 | 0 | 0 | 0 |
| microtasks | go | cold | 3303200 | 3303200 | 3303200 | 0 | 0 | 0 |
| microtasks | go | cold | 3201300 | 2905100 | 4894500 | 0 | 0 | 0 |
| microtasks | go | cold | 3060900 | 2808900 | 3768200 | 0 | 0 | 0 |
| microtasks | go | cold | 3199500 | 3199500 | 3199500 | 0 | 0 | 0 |
| microtasks | go | cold | 3149400 | 2866000 | 3547000 | 0 | 0 | 0 |
| microtasks | go | cold | 3110000 | 2790900 | 4435100 | 0 | 0 | 0 |
| microtasks | go | cold | 3232000 | 3232000 | 3232000 | 0 | 0 | 0 |
| microtasks | go | cold | 3078800 | 2843200 | 3568600 | 0 | 0 | 0 |
| microtasks | go | cold | 3362100 | 3019400 | 3878000 | 0 | 0 | 0 |
| modules | go | cold | 3470200 | 3470200 | 3470200 | 0 | 0 | 0 |
| modules | go | cold | 3047800 | 2753300 | 3709700 | 0 | 0 | 0 |
| modules | go | cold | 3153400 | 2845600 | 4308400 | 0 | 0 | 0 |
| modules | go | cold | 3153900 | 3153900 | 3153900 | 0 | 0 | 0 |
| modules | go | cold | 2937500 | 2745100 | 3340200 | 0 | 0 | 0 |
| modules | go | cold | 3508900 | 2887300 | 4374400 | 0 | 0 | 0 |
| modules | go | cold | 3139400 | 3139400 | 3139400 | 0 | 0 | 0 |
| modules | go | cold | 3304100 | 2962100 | 4108900 | 0 | 0 | 0 |
| modules | go | cold | 3033600 | 2778200 | 4236900 | 0 | 0 | 0 |
| modules | go | cold | 2856500 | 2856500 | 2856500 | 0 | 0 | 0 |
| modules | go | cold | 2971300 | 2718200 | 3441000 | 0 | 0 | 0 |
| modules | go | cold | 3364400 | 3065100 | 3813100 | 0 | 0 | 0 |
| modules | go | cold | 5269900 | 5269900 | 5269900 | 0 | 0 | 0 |
| modules | go | cold | 3345900 | 3103900 | 3883400 | 0 | 0 | 0 |
| modules | go | cold | 3202500 | 2803600 | 4270900 | 0 | 0 | 0 |
| ops | go | cold | 3093800 | 3093800 | 3093800 | 0 | 0 | 0 |
| ops | go | cold | 3254900 | 2939400 | 3736700 | 0 | 0 | 0 |
| ops | go | cold | 3098000 | 2851000 | 3726400 | 0 | 0 | 0 |
| ops | go | cold | 3410300 | 3410300 | 3410300 | 0 | 0 | 0 |
| ops | go | cold | 3132200 | 2883200 | 3951100 | 0 | 0 | 0 |
| ops | go | cold | 3132200 | 2849900 | 4175100 | 0 | 0 | 0 |
| ops | go | cold | 4255101 | 4255101 | 4255101 | 0 | 0 | 0 |
| ops | go | cold | 3314600 | 2975500 | 3809100 | 0 | 0 | 0 |
| ops | go | cold | 3222000 | 2898400 | 3757700 | 0 | 0 | 0 |
| ops | go | cold | 4928400 | 4928400 | 4928400 | 0 | 0 | 0 |
| ops | go | cold | 3035400 | 2815900 | 3318700 | 0 | 0 | 0 |
| ops | go | cold | 3494700 | 3135900 | 4482200 | 0 | 0 | 0 |
| ops | go | cold | 3509200 | 3509200 | 3509200 | 0 | 0 | 0 |
| ops | go | cold | 3240300 | 2969800 | 3709900 | 0 | 0 | 0 |
| ops | go | cold | 3303600 | 2976600 | 3935900 | 0 | 0 | 0 |
| promises | go | cold | 3357800 | 3357800 | 3357800 | 0 | 0 | 0 |
| promises | go | cold | 2946100 | 2729700 | 3416600 | 0 | 0 | 0 |
| promises | go | cold | 3150100 | 2816900 | 4155200 | 0 | 0 | 0 |
| promises | go | cold | 2990700 | 2990700 | 2990700 | 0 | 0 | 0 |
| promises | go | cold | 3180100 | 2880800 | 3902300 | 0 | 0 | 0 |
| promises | go | cold | 2966900 | 2788900 | 3434600 | 0 | 0 | 0 |
| promises | go | cold | 3002700 | 3002700 | 3002700 | 0 | 0 | 0 |
| promises | go | cold | 3349100 | 2855900 | 5826000 | 0 | 0 | 0 |
| promises | go | cold | 4185400 | 3472300 | 6637300 | 0 | 0 | 0 |
| promises | go | cold | 7969900 | 7969900 | 7969900 | 0 | 0 | 0 |
| promises | go | cold | 4854700 | 4214000 | 6466800 | 0 | 0 | 0 |
| promises | go | cold | 3547600 | 3076700 | 4548200 | 0 | 0 | 0 |
| promises | go | cold | 3263000 | 2960600 | 3783300 | 0 | 0 | 0 |
| promises | go | cold | 3058700 | 3058700 | 3058700 | 0 | 0 | 0 |
| promises | go | cold | 2986200 | 2759200 | 3396400 | 0 | 0 | 0 |
| promises | go | cold | 3071600 | 2789600 | 4178800 | 0 | 0 | 0 |
| string_methods | go | cold | 4007300 | 4007300 | 4007300 | 0 | 0 | 0 |
| string_methods | go | cold | 3542400 | 3256000 | 4117800 | 0 | 0 | 0 |
| string_methods | go | cold | 3299400 | 2964700 | 3881600 | 0 | 0 | 0 |
| string_methods | go | cold | 3598600 | 3598600 | 3598600 | 0 | 0 | 0 |
| string_methods | go | cold | 3407400 | 3031200 | 3899400 | 0 | 0 | 0 |
| string_methods | go | cold | 3536000 | 3153700 | 4488100 | 0 | 0 | 0 |
| string_methods | go | cold | 3520600 | 3520600 | 3520600 | 0 | 0 | 0 |
| string_methods | go | cold | 3536100 | 3157000 | 4614600 | 0 | 0 | 0 |
| string_methods | go | cold | 3505100 | 3188500 | 4109800 | 0 | 0 | 0 |
| string_methods | go | cold | 3911600 | 3911600 | 3911600 | 0 | 0 | 0 |
| string_methods | go | cold | 3305000 | 3056900 | 3958900 | 0 | 0 | 0 |
| string_methods | go | cold | 3487800 | 3052001 | 4812200 | 0 | 0 | 0 |
| string_methods | go | cold | 3888300 | 3888300 | 3888300 | 0 | 0 | 0 |
| string_methods | go | cold | 3448600 | 3204900 | 3949400 | 0 | 0 | 0 |
| string_methods | go | cold | 3341400 | 3004200 | 3880000 | 0 | 0 | 0 |
| switch | go | cold | 3496600 | 3496600 | 3496600 | 0 | 0 | 0 |
| switch | go | cold | 3222600 | 2983500 | 3923900 | 0 | 0 | 0 |
| switch | go | cold | 3275000 | 2880800 | 4357800 | 0 | 0 | 0 |
| switch | go | cold | 4435700 | 4435700 | 4435700 | 0 | 0 | 0 |
| switch | go | cold | 3036001 | 2791700 | 3762800 | 0 | 0 | 0 |
| switch | go | cold | 3216000 | 2919700 | 3747300 | 0 | 0 | 0 |
| switch | go | cold | 3435100 | 3435100 | 3435100 | 0 | 0 | 0 |
| switch | go | cold | 3386101 | 3077100 | 3839600 | 0 | 0 | 0 |
| switch | go | cold | 3199801 | 2869300 | 4032101 | 0 | 0 | 0 |
| switch | go | cold | 3917701 | 3917701 | 3917701 | 0 | 0 | 0 |
| switch | go | cold | 3130800 | 2829200 | 3805400 | 0 | 0 | 0 |
| switch | go | cold | 3735300 | 2817900 | 5551100 | 0 | 0 | 0 |
| switch | go | cold | 5445300 | 5445300 | 5445300 | 0 | 0 | 0 |
| switch | go | cold | 3691200 | 3198001 | 5378800 | 0 | 0 | 0 |
| switch | go | cold | 3310100 | 2942200 | 4508800 | 0 | 0 | 0 |
| throws | go | cold | 2929101 | 2929101 | 2929101 | 0 | 0 | 0 |
| throws | go | cold | 3351800 | 3023000 | 4178800 | 0 | 0 | 0 |
| throws | go | cold | 3135700 | 2846300 | 3727500 | 0 | 0 | 0 |
| throws | go | cold | 3780801 | 3780801 | 3780801 | 0 | 0 | 0 |
| throws | go | cold | 3341500 | 3058900 | 3779900 | 0 | 0 | 0 |
| throws | go | cold | 3457600 | 3053600 | 4314500 | 0 | 0 | 0 |
| throws | go | cold | 2995000 | 2995000 | 2995000 | 0 | 0 | 0 |
| throws | go | cold | 3105900 | 2847000 | 3766100 | 0 | 0 | 0 |
| throws | go | cold | 3131400 | 2827000 | 3623800 | 0 | 0 | 0 |
| throws | go | cold | 3266800 | 3266800 | 3266800 | 0 | 0 | 0 |
| throws | go | cold | 3310900 | 3101701 | 3640800 | 0 | 0 | 0 |
| throws | go | cold | 3315200 | 2974000 | 4362200 | 0 | 0 | 0 |
| throws | go | cold | 4860800 | 4860800 | 4860800 | 0 | 0 | 0 |
| throws | go | cold | 3062300 | 2731500 | 3929600 | 0 | 0 | 0 |
| throws | go | cold | 3137000 | 2837400 | 3734500 | 0 | 0 | 0 |
| try_catch | go | cold | 3042800 | 3042800 | 3042800 | 0 | 0 | 0 |
| try_catch | go | cold | 3354700 | 3063601 | 4025000 | 0 | 0 | 0 |
| try_catch | go | cold | 3454200 | 3111700 | 4113800 | 0 | 0 | 0 |
| try_catch | go | cold | 4843800 | 4843800 | 4843800 | 0 | 0 | 0 |
| try_catch | go | cold | 4143500 | 3313000 | 5753500 | 0 | 0 | 0 |
| try_catch | go | cold | 3360900 | 3066800 | 3948700 | 0 | 0 | 0 |
| try_catch | go | cold | 3457800 | 3191400 | 3988500 | 0 | 0 | 0 |
| try_catch | go | cold | 3969200 | 3969200 | 3969200 | 0 | 0 | 0 |
| try_catch | go | cold | 3495100 | 3191700 | 3968400 | 0 | 0 | 0 |
| try_catch | go | cold | 3424300 | 3033300 | 4518800 | 0 | 0 | 0 |
| try_catch | go | cold | 4749200 | 4749200 | 4749200 | 0 | 0 | 0 |
| try_catch | go | cold | 3219400 | 2947100 | 3718800 | 0 | 0 | 0 |
| try_catch | go | cold | 3392300 | 3075700 | 4217400 | 0 | 0 | 0 |
| try_catch | go | cold | 3090900 | 3090900 | 3090900 | 0 | 0 | 0 |
| try_catch | go | cold | 3368901 | 3051100 | 3762100 | 0 | 0 | 0 |
| try_catch | go | cold | 3433000 | 3077700 | 4393200 | 0 | 0 | 0 |
| type_erasure | go | cold | 3003500 | 3003500 | 3003500 | 0 | 0 | 0 |
| type_erasure | go | cold | 3163400 | 2888800 | 3738700 | 0 | 0 | 0 |
| type_erasure | go | cold | 3277500 | 3018700 | 3960000 | 0 | 0 | 0 |
| type_erasure | go | cold | 4475700 | 4475700 | 4475700 | 0 | 0 | 0 |
| type_erasure | go | cold | 3307600 | 3036300 | 3975300 | 0 | 0 | 0 |
| type_erasure | go | cold | 3345500 | 3019300 | 4138000 | 0 | 0 | 0 |
| type_erasure | go | cold | 3353800 | 3353800 | 3353800 | 0 | 0 | 0 |
| type_erasure | go | cold | 3064200 | 2794800 | 3558400 | 0 | 0 | 0 |
| type_erasure | go | cold | 3316300 | 2999500 | 3939000 | 0 | 0 | 0 |
| type_erasure | go | cold | 3280100 | 3280100 | 3280100 | 0 | 0 | 0 |
| type_erasure | go | cold | 3436500 | 3138700 | 3957300 | 0 | 0 | 0 |
| type_erasure | go | cold | 3715700 | 3160900 | 4681100 | 0 | 0 | 0 |
| type_erasure | go | cold | 4212300 | 4212300 | 4212300 | 0 | 0 | 0 |
| type_erasure | go | cold | 3443000 | 2918900 | 4298500 | 0 | 0 | 0 |
| type_erasure | go | cold | 3496900 | 3015100 | 4330800 | 0 | 0 | 0 |
| utilities | go | cold | 4931600 | 4931600 | 4931600 | 0 | 0 | 0 |
| utilities | go | cold | 3737000 | 3250400 | 4464200 | 0 | 0 | 0 |
| utilities | go | cold | 3260900 | 2961500 | 4551200 | 0 | 0 | 0 |
| utilities | go | cold | 3359300 | 3359300 | 3359300 | 0 | 0 | 0 |
| utilities | go | cold | 3114300 | 2887300 | 3523500 | 0 | 0 | 0 |
| utilities | go | cold | 3364800 | 2975700 | 3976400 | 0 | 0 | 0 |
| utilities | go | cold | 3959100 | 3959100 | 3959100 | 0 | 0 | 0 |
| utilities | go | cold | 3592100 | 3230100 | 4316700 | 0 | 0 | 0 |
| utilities | go | cold | 3729800 | 3146600 | 6005900 | 0 | 0 | 0 |
| utilities | go | cold | 3969600 | 3969600 | 3969600 | 0 | 0 | 0 |
| utilities | go | cold | 3288800 | 3072400 | 3751300 | 0 | 0 | 0 |
| utilities | go | cold | 3203600 | 2933500 | 3869600 | 0 | 0 | 0 |
| utilities | go | cold | 3582300 | 3582300 | 3582300 | 0 | 0 | 0 |
| utilities | go | cold | 3380300 | 3154700 | 3854700 | 0 | 0 | 0 |
| utilities | go | cold | 3344400 | 2978400 | 4473000 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3200600 | 3200600 | 3200600 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 2951100 | 2713300 | 3286500 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3094100 | 2778600 | 3583500 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3218300 | 3218300 | 3218300 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3330800 | 3057500 | 3689700 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3531600 | 3072600 | 5122100 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 5016000 | 5016000 | 5016000 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 4619600 | 3564200 | 9428000 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 4554500 | 3582400 | 6264500 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 6508200 | 6508200 | 6508200 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 4291900 | 3588600 | 6984301 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3685400 | 2930100 | 4828600 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3260400 | 2994200 | 3763500 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3326400 | 3326400 | 3326400 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3413701 | 3083700 | 3937400 | 0 | 0 | 0 |
| scaled-fib-1 | go | cold | 3396800 | 2960600 | 4236500 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 21120800 | 21120800 | 21120800 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 20793600 | 19746601 | 24815300 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 21710500 | 21710500 | 21710500 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 20669900 | 19394700 | 22201400 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 21601900 | 21601900 | 21601900 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 21419700 | 19970900 | 26250300 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 20755000 | 20755000 | 20755000 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 20242000 | 19160200 | 21683500 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 19247300 | 19247300 | 19247300 | 0 | 0 | 0 |
| scaled-fib-500 | go | cold | 20557000 | 18990800 | 21637800 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 4151400 | 4151400 | 4151400 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3459600 | 3209500 | 3900300 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3329800 | 2945400 | 4277800 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3458500 | 3458500 | 3458500 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 2987200 | 2743400 | 3848100 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3181800 | 2859200 | 3627500 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3527000 | 3527000 | 3527000 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3359300 | 3092400 | 3826300 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3355900 | 3002300 | 4629900 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3260600 | 3260600 | 3260600 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3210000 | 2927500 | 3795400 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3213600 | 2854300 | 4067200 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3399900 | 3399900 | 3399900 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3179200 | 2925500 | 3719500 | 0 | 0 | 0 |
| scaled-array-1 | go | cold | 3340900 | 2912400 | 4291100 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3277300 | 3277300 | 3277300 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3205300 | 3020700 | 3694900 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3493700 | 3091400 | 4038600 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 4642100 | 4642100 | 4642100 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3874700 | 3080900 | 7696300 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3554100 | 3100500 | 4941799 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3380700 | 3132600 | 3863000 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3741400 | 3741400 | 3741400 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3650800 | 3283000 | 4250900 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3493400 | 3149500 | 4082500 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 6588800 | 6588800 | 6588800 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 4339400 | 3403200 | 6747000 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3259200 | 3004500 | 3813600 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3227700 | 3008800 | 3897900 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3215800 | 3215800 | 3215800 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3403200 | 3041800 | 4102700 | 0 | 0 | 0 |
| scaled-array-500 | go | cold | 3525900 | 3192000 | 4343400 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3622100 | 3622100 | 3622100 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3151800 | 2932600 | 3472700 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3211900 | 2957100 | 3595100 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3359000 | 3359000 | 3359000 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3316200 | 2996900 | 3732300 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3180800 | 2869600 | 4377100 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 4241500 | 4241500 | 4241500 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3349300 | 2984000 | 4143000 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 2977900 | 2764800 | 3390700 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3313200 | 3313200 | 3313200 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3224700 | 2950600 | 3585800 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3325600 | 2972900 | 4271000 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3080400 | 3080400 | 3080400 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3374200 | 3024600 | 3988900 | 0 | 0 | 0 |
| scaled-string-1 | go | cold | 3143300 | 2825600 | 3766700 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 3756700 | 3756700 | 3756700 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 4307500 | 3913600 | 4783000 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 4291300 | 3589100 | 5591300 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 3552700 | 3552700 | 3552700 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 3836900 | 3540400 | 5985500 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 4210400 | 3725000 | 5112200 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 3626400 | 3626400 | 3626400 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 4249800 | 3849100 | 4998800 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 4308100 | 3675800 | 6107800 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 4825000 | 4825000 | 4825000 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 4584400 | 3977900 | 5541900 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 4249700 | 3595300 | 5361600 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 5579801 | 5579801 | 5579801 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 4260800 | 3756300 | 4942600 | 0 | 0 | 0 |
| scaled-string-500 | go | cold | 5027000 | 4072700 | 6550200 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 4997400 | 4997400 | 4997400 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3366800 | 3046700 | 3818500 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3482400 | 3104700 | 4359100 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3413000 | 3413000 | 3413000 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3624600 | 2982400 | 4610800 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3957600 | 3132100 | 5541900 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3830100 | 3830100 | 3830100 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3996100 | 3477500 | 4842300 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3459300 | 3025900 | 4225900 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3879100 | 3879100 | 3879100 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3534000 | 3107201 | 4440300 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3585900 | 3097700 | 5035500 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 4177300 | 4177300 | 4177300 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3722700 | 3177000 | 4629900 | 0 | 0 | 0 |
| scaled-json-1 | go | cold | 3590100 | 3005000 | 4777400 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 6340100 | 6340100 | 6340100 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 7837900 | 6685100 | 9171800 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 8369001 | 6745700 | 10453000 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 18344400 | 18344400 | 18344400 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 16290700 | 10959300 | 28673100 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 23275401 | 23275401 | 23275401 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 18961400 | 11993700 | 25560101 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 16531800 | 11492500 | 22919300 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 14595100 | 14595100 | 14595100 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 16137300 | 12137600 | 22909500 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 12330100 | 12330100 | 12330100 | 0 | 0 | 0 |
| scaled-json-500 | go | cold | 17419000 | 9097100 | 24096100 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 4590500 | 4590500 | 4590500 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 4896600 | 3741000 | 9741400 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 6163700 | 4648000 | 13239100 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 7726700 | 7726700 | 7726700 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 6621000 | 4611800 | 12791100 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 4697900 | 3786900 | 7365300 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 4419900 | 3602000 | 5406100 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 4419400 | 4419400 | 4419400 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 3836500 | 3354900 | 4584300 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 4458200 | 3302800 | 7284899 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 4195200 | 4195200 | 4195200 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 4431100 | 3489100 | 5971200 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 3336800 | 2934800 | 4552100 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 3859700 | 3045300 | 5729700 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 5417100 | 5417100 | 5417100 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 5404300 | 4091400 | 11031800 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 3707800 | 3096700 | 4601000 | 0 | 0 | 0 |
| scaled-promises-1 | go | cold | 3459100 | 2976300 | 4157400 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 5739499 | 5739499 | 5739499 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4240300 | 3708700 | 5395300 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4015200 | 3566500 | 5326900 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4072900 | 4072900 | 4072900 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4369100 | 3834500 | 5275000 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4508300 | 3941400 | 5407300 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 5812100 | 5812100 | 5812100 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 3992800 | 3682200 | 4549600 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4334400 | 3761600 | 5572600 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4529800 | 4529800 | 4529800 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4468100 | 3661300 | 5980400 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4558600 | 3793200 | 5412500 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4202800 | 4202800 | 4202800 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4198500 | 3763100 | 5072500 | 0 | 0 | 0 |
| scaled-promises-500 | go | cold | 4467900 | 3749700 | 6279400 | 0 | 0 | 0 |
| apis | node | warm | 1650500 | 1650500 | 1650500 | 1101000 | 0 | 1 |
| apis | node | warm | 1403600 | 1206800 | 2232200 | 929333 | 0 | 1 |
| apis | node | warm | 1002500 | 748300 | 1670900 | 697885 | 0 | 1 |
| apis | node | warm | 798200 | 595800 | 1307300 | 500309 | 0 | 1 |
| apis | node | warm | 731400 | 501700 | 1259300 | 451944 | 0 | 1 |
| apis | node | warm | 2608600 | 2608600 | 2608600 | 1837000 | 0 | 1 |
| apis | node | warm | 2116900 | 1532600 | 2459300 | 1267667 | 0 | 1 |
| apis | node | warm | 1105300 | 870300 | 1551200 | 664484 | 0 | 1 |
| apis | node | warm | 897100 | 722800 | 1355400 | 540565 | 0 | 1 |
| apis | node | warm | 626900 | 513800 | 1358900 | 460355 | 0 | 1 |
| apis | node | warm | 762700 | 522900 | 1298600 | 474118 | 0 | 1 |
| apis | node | warm | 1860500 | 1860500 | 1860500 | 1280000 | 0 | 1 |
| apis | node | warm | 1715400 | 1328800 | 2229200 | 1035222 | 0 | 1 |
| apis | node | warm | 1558800 | 1173100 | 2294900 | 1055069 | 0 | 1 |
| apis | node | warm | 818200 | 677700 | 1434300 | 517145 | 0 | 1 |
| apis | node | warm | 762500 | 574400 | 1219500 | 443036 | 0 | 1 |
| apis | node | warm | 646000 | 534300 | 1123100 | 392744 | 0 | 1 |
| apis | node | warm | 1733300 | 1733300 | 1733300 | 1076000 | 0 | 1 |
| apis | node | warm | 1253700 | 959400 | 1537200 | 735250 | 0 | 1 |
| apis | node | warm | 914200 | 658300 | 1498000 | 560039 | 0 | 1 |
| apis | node | warm | 893900 | 580600 | 1532800 | 567608 | 0 | 1 |
| apis | node | warm | 813100 | 618100 | 1343600 | 473396 | 0 | 1 |
| apis | node | warm | 2013500 | 2013500 | 2013500 | 1317000 | 0 | 1 |
| apis | node | warm | 1663100 | 1321300 | 1850400 | 968300 | 0 | 1 |
| apis | node | warm | 1063000 | 761300 | 1538200 | 622316 | 0 | 1 |
| apis | node | warm | 872500 | 664100 | 1362700 | 521296 | 0 | 1 |
| apis | node | warm | 744100 | 509400 | 1363200 | 489951 | 0 | 1 |
| array_methods | node | warm | 1722700 | 1722700 | 1722700 | 1124000 | 0 | 1 |
| array_methods | node | warm | 1210700 | 1020500 | 1471400 | 749000 | 0 | 1 |
| array_methods | node | warm | 966400 | 818200 | 1398300 | 558566 | 0 | 1 |
| array_methods | node | warm | 860400 | 668600 | 1380000 | 501987 | 0 | 1 |
| array_methods | node | warm | 851700 | 618700 | 1382400 | 515659 | 0 | 1 |
| array_methods | node | warm | 2242700 | 2242700 | 2242700 | 1301000 | 0 | 1 |
| array_methods | node | warm | 1694300 | 1497400 | 2714100 | 1103111 | 0 | 1 |
| array_methods | node | warm | 1162900 | 897000 | 1729100 | 731857 | 0 | 1 |
| array_methods | node | warm | 749000 | 590700 | 1670800 | 552737 | 0 | 1 |
| array_methods | node | warm | 821400 | 661000 | 1312000 | 494646 | 0 | 1 |
| array_methods | node | warm | 720600 | 602500 | 1199500 | 441193 | 0 | 1 |
| array_methods | node | warm | 2015900 | 2015900 | 2015900 | 1322000 | 0 | 1 |
| array_methods | node | warm | 1600300 | 1261400 | 2190200 | 952917 | 0 | 1 |
| array_methods | node | warm | 1183000 | 935800 | 1879900 | 748033 | 0 | 1 |
| array_methods | node | warm | 993200 | 643500 | 1709600 | 626776 | 0 | 1 |
| array_methods | node | warm | 783800 | 563800 | 1382400 | 526456 | 0 | 1 |
| array_methods | node | warm | 734700 | 598000 | 1238000 | 473471 | 0 | 1 |
| array_methods | node | warm | 2320700 | 2320700 | 2320700 | 1685000 | 0 | 1 |
| array_methods | node | warm | 1418900 | 941200 | 1619000 | 845083 | 0 | 1 |
| array_methods | node | warm | 994400 | 798100 | 1497000 | 669579 | 0 | 1 |
| array_methods | node | warm | 965100 | 551800 | 1717600 | 625739 | 0 | 1 |
| array_methods | node | warm | 713600 | 603500 | 1182400 | 440138 | 0 | 1 |
| array_methods | node | warm | 751700 | 579000 | 1227300 | 453170 | 0 | 1 |
| array_methods | node | warm | 1501800 | 1501800 | 1501800 | 940000 | 0 | 1 |
| array_methods | node | warm | 1209200 | 1126000 | 1385200 | 748500 | 0 | 1 |
| array_methods | node | warm | 832900 | 656100 | 1322500 | 535764 | 0 | 1 |
| array_methods | node | warm | 932600 | 601500 | 1559400 | 588142 | 0 | 1 |
| array_methods | node | warm | 844900 | 624000 | 1346800 | 514368 | 0 | 1 |
| async | node | warm | 2188100 | 2188100 | 2188100 | 1332000 | 0 | 1 |
| async | node | warm | 1683000 | 1264100 | 1961500 | 1059222 | 0 | 1 |
| async | node | warm | 1367700 | 1021600 | 2564300 | 1016989 | 0 | 1 |
| async | node | warm | 1046200 | 779800 | 1645600 | 702768 | 0 | 1 |
| async | node | warm | 1068700 | 693100 | 1767500 | 697490 | 0 | 1 |
| async | node | warm | 1561700 | 1561700 | 1561700 | 937000 | 0 | 1 |
| async | node | warm | 1674200 | 1343300 | 4263600 | 1057000 | 0 | 1 |
| async | node | warm | 1343800 | 980200 | 2026300 | 879741 | 0 | 1 |
| async | node | warm | 930200 | 753400 | 1471600 | 626235 | 0 | 1 |
| async | node | warm | 814800 | 629100 | 1314200 | 515605 | 0 | 1 |
| async | node | warm | 860300 | 597100 | 1313700 | 534235 | 0 | 1 |
| async | node | warm | 1511100 | 1511100 | 1511100 | 949000 | 0 | 1 |
| async | node | warm | 1580100 | 1456000 | 2488700 | 1143333 | 0 | 1 |
| async | node | warm | 983700 | 794200 | 1578700 | 649017 | 0 | 1 |
| async | node | warm | 1094900 | 804900 | 1938500 | 833867 | 0 | 1 |
| async | node | warm | 1769400 | 1769400 | 1769400 | 1190000 | 0 | 1 |
| async | node | warm | 1562800 | 1393300 | 2036500 | 1109375 | 0 | 1 |
| async | node | warm | 1536500 | 1054900 | 2906400 | 1036000 | 0 | 1 |
| async | node | warm | 1367800 | 935900 | 2295300 | 1008187 | 0 | 1 |
| async | node | warm | 997400 | 661800 | 1903200 | 714545 | 0 | 1 |
| async | node | warm | 832100 | 699100 | 1410900 | 560005 | 0 | 1 |
| async | node | warm | 772500 | 636700 | 1239700 | 494105 | 0 | 1 |
| async | node | warm | 1566500 | 1566500 | 1566500 | 1023000 | 0 | 1 |
| async | node | warm | 1475700 | 1265300 | 1661400 | 933900 | 0 | 1 |
| async | node | warm | 941700 | 714100 | 2200200 | 770977 | 0 | 1 |
| async | node | warm | 1038000 | 641500 | 1907900 | 710805 | 0 | 1 |
| async | node | warm | 854900 | 646200 | 1417400 | 537107 | 0 | 1 |
| async | node | warm | 836200 | 647300 | 1318800 | 542137 | 0 | 1 |
| for_of | node | warm | 1504400 | 1504400 | 1504400 | 1000000 | 0 | 1 |
| for_of | node | warm | 1383200 | 1102200 | 1909600 | 884500 | 0 | 1 |
| for_of | node | warm | 1021500 | 750700 | 1571600 | 683188 | 0 | 1 |
| for_of | node | warm | 1060900 | 641000 | 1505100 | 608248 | 0 | 1 |
| for_of | node | warm | 704000 | 600400 | 1060500 | 402520 | 0 | 1 |
| for_of | node | warm | 662900 | 536000 | 1103100 | 402535 | 0 | 1 |
| for_of | node | warm | 1443100 | 1443100 | 1443100 | 867000 | 0 | 1 |
| for_of | node | warm | 1288000 | 1072900 | 1860200 | 778250 | 0 | 1 |
| for_of | node | warm | 879800 | 674200 | 1560700 | 555000 | 0 | 1 |
| for_of | node | warm | 834300 | 659000 | 1266600 | 478967 | 0 | 1 |
| for_of | node | warm | 762300 | 599900 | 1177200 | 425339 | 0 | 1 |
| for_of | node | warm | 1517900 | 1517900 | 1517900 | 929000 | 0 | 1 |
| for_of | node | warm | 1307000 | 1091500 | 2055900 | 797667 | 0 | 1 |
| for_of | node | warm | 1015800 | 845400 | 1595900 | 640189 | 0 | 1 |
| for_of | node | warm | 808800 | 574000 | 1423900 | 536760 | 0 | 1 |
| for_of | node | warm | 720300 | 560100 | 1156300 | 408190 | 0 | 1 |
| for_of | node | warm | 608100 | 498400 | 1273300 | 411887 | 0 | 1 |
| for_of | node | warm | 1476100 | 1476100 | 1476100 | 876000 | 0 | 1 |
| for_of | node | warm | 1248700 | 1160900 | 1616800 | 745417 | 0 | 1 |
| for_of | node | warm | 1031900 | 759800 | 1490100 | 628194 | 0 | 1 |
| for_of | node | warm | 766100 | 577000 | 1178500 | 420356 | 0 | 1 |
| for_of | node | warm | 670800 | 534500 | 1049400 | 371425 | 0 | 1 |
| for_of | node | warm | 2683800 | 2683800 | 2683800 | 1978000 | 0 | 1 |
| for_of | node | warm | 1950800 | 1629100 | 2248800 | 1288083 | 0 | 1 |
| for_of | node | warm | 926200 | 654400 | 1317700 | 534093 | 0 | 1 |
| for_of | node | warm | 755300 | 623900 | 1199900 | 430425 | 0 | 1 |
| for_of | node | warm | 699200 | 563200 | 1127100 | 389373 | 0 | 1 |
| for_of | node | warm | 634400 | 541900 | 1048400 | 368322 | 0 | 1 |
| generics | node | warm | 1416900 | 1416900 | 1416900 | 875000 | 0 | 1 |
| generics | node | warm | 1352600 | 1132100 | 1606500 | 748700 | 0 | 1 |
| generics | node | warm | 1240200 | 667400 | 1774300 | 745683 | 0 | 1 |
| generics | node | warm | 712700 | 554400 | 1120200 | 429639 | 0 | 1 |
| generics | node | warm | 652100 | 472600 | 1128500 | 386207 | 0 | 1 |
| generics | node | warm | 627300 | 472500 | 1110500 | 389226 | 0 | 1 |
| generics | node | warm | 1544600 | 1544600 | 1544600 | 988000 | 0 | 1 |
| generics | node | warm | 1180500 | 960600 | 1415000 | 697700 | 0 | 1 |
| generics | node | warm | 1227600 | 908000 | 1867000 | 789931 | 0 | 1 |
| generics | node | warm | 652200 | 556900 | 1006300 | 384270 | 0 | 1 |
| generics | node | warm | 736400 | 582700 | 1201800 | 474230 | 0 | 1 |
| generics | node | warm | 1445100 | 1445100 | 1445100 | 960000 | 0 | 1 |
| generics | node | warm | 1533400 | 923200 | 1831200 | 924500 | 0 | 1 |
| generics | node | warm | 866600 | 663000 | 1191000 | 503080 | 0 | 1 |
| generics | node | warm | 697500 | 571900 | 1155300 | 404002 | 0 | 1 |
| generics | node | warm | 677900 | 466100 | 1165400 | 404479 | 0 | 1 |
| generics | node | warm | 1382100 | 1382100 | 1382100 | 909000 | 0 | 1 |
| generics | node | warm | 1546300 | 1051700 | 2330100 | 1015000 | 0 | 1 |
| generics | node | warm | 1050600 | 616700 | 1874400 | 686226 | 0 | 1 |
| generics | node | warm | 747900 | 615800 | 1263600 | 444249 | 0 | 1 |
| generics | node | warm | 673100 | 503500 | 1140200 | 391463 | 0 | 1 |
| generics | node | warm | 667400 | 501100 | 1160900 | 414577 | 0 | 1 |
| generics | node | warm | 1476900 | 1476900 | 1476900 | 994000 | 0 | 1 |
| generics | node | warm | 1268500 | 1063600 | 1685000 | 743778 | 0 | 1 |
| generics | node | warm | 967400 | 765400 | 1426700 | 595527 | 0 | 1 |
| generics | node | warm | 825400 | 624300 | 1322500 | 464952 | 0 | 1 |
| generics | node | warm | 660000 | 496700 | 1155500 | 384170 | 0 | 1 |
| generics | node | warm | 779100 | 555600 | 1276900 | 477829 | 0 | 1 |
| microtasks | node | warm | 1634800 | 1634800 | 1634800 | 1022000 | 0 | 1 |
| microtasks | node | warm | 1214700 | 988100 | 1414900 | 702571 | 0 | 1 |
| microtasks | node | warm | 870500 | 757900 | 1235900 | 503373 | 0 | 1 |
| microtasks | node | warm | 684100 | 579100 | 1141800 | 412234 | 0 | 1 |
| microtasks | node | warm | 713400 | 456600 | 1267300 | 434130 | 0 | 1 |
| microtasks | node | warm | 1480500 | 1480500 | 1480500 | 990000 | 0 | 1 |
| microtasks | node | warm | 1640200 | 1070000 | 2347800 | 1116800 | 0 | 1 |
| microtasks | node | warm | 970100 | 722700 | 1478900 | 576185 | 0 | 1 |
| microtasks | node | warm | 996100 | 493400 | 1598600 | 577863 | 0 | 1 |
| microtasks | node | warm | 724300 | 535500 | 1224700 | 409502 | 0 | 1 |
| microtasks | node | warm | 670700 | 527200 | 1065500 | 362743 | 0 | 1 |
| microtasks | node | warm | 1466100 | 1466100 | 1466100 | 867000 | 0 | 1 |
| microtasks | node | warm | 1274900 | 1130800 | 1785300 | 779400 | 0 | 1 |
| microtasks | node | warm | 959200 | 742300 | 1474500 | 613561 | 0 | 1 |
| microtasks | node | warm | 913100 | 629800 | 1453400 | 533482 | 0 | 1 |
| microtasks | node | warm | 627800 | 521200 | 1114600 | 381658 | 0 | 1 |
| microtasks | node | warm | 624200 | 476900 | 958100 | 348442 | 0 | 1 |
| microtasks | node | warm | 2156000 | 2156000 | 2156000 | 1335000 | 0 | 1 |
| microtasks | node | warm | 1422500 | 1044500 | 1792200 | 770000 | 0 | 1 |
| microtasks | node | warm | 901400 | 728800 | 1387400 | 524115 | 0 | 1 |
| microtasks | node | warm | 630300 | 436400 | 1174700 | 400302 | 0 | 1 |
| microtasks | node | warm | 681100 | 506700 | 1312200 | 415425 | 0 | 1 |
| microtasks | node | warm | 1430000 | 1430000 | 1430000 | 863000 | 0 | 1 |
| microtasks | node | warm | 1173200 | 1101600 | 1691700 | 660417 | 0 | 1 |
| microtasks | node | warm | 1059300 | 768000 | 1714800 | 633330 | 0 | 1 |
| microtasks | node | warm | 793000 | 567800 | 1321000 | 466085 | 0 | 1 |
| microtasks | node | warm | 704500 | 519000 | 1253600 | 411868 | 0 | 1 |
| microtasks | node | warm | 675100 | 501800 | 1359400 | 420375 | 0 | 1 |
| modules | node | warm | 2510800 | 2510800 | 2510800 | 1877000 | 0 | 2 |
| modules | node | warm | 2143800 | 1768000 | 2972500 | 1661889 | 0 | 2 |
| modules | node | warm | 1858300 | 1296900 | 2994900 | 1418436 | 0 | 2 |
| modules | node | warm | 1539700 | 1179400 | 2322600 | 1154638 | 0 | 2 |
| modules | node | warm | 1475500 | 1117700 | 2484100 | 1179966 | 0 | 2 |
| modules | node | warm | 2506500 | 2506500 | 2506500 | 1946000 | 0 | 2 |
| modules | node | warm | 1925100 | 1573300 | 2560200 | 1436556 | 0 | 2 |
| modules | node | warm | 1456200 | 1146300 | 2099200 | 1101272 | 0 | 2 |
| modules | node | warm | 1372900 | 1099200 | 2073499 | 1033978 | 0 | 2 |
| modules | node | warm | 1296600 | 1010000 | 2101600 | 983848 | 0 | 2 |
| modules | node | warm | 4139800 | 4139800 | 4139800 | 3625000 | 0 | 2 |
| modules | node | warm | 2199400 | 1560400 | 2905600 | 1662000 | 0 | 2 |
| modules | node | warm | 1857500 | 1132700 | 2937800 | 1501802 | 0 | 2 |
| modules | node | warm | 1777100 | 1256300 | 2894100 | 1421871 | 0 | 2 |
| modules | node | warm | 1384300 | 1103600 | 2459800 | 1147448 | 0 | 2 |
| modules | node | warm | 1301800 | 1019700 | 2009900 | 1010036 | 0 | 2 |
| modules | node | warm | 2281300 | 2281300 | 2281300 | 1761000 | 0 | 2 |
| modules | node | warm | 2106100 | 1634900 | 3063600 | 1798900 | 0 | 2 |
| modules | node | warm | 1530300 | 1117600 | 2541600 | 1233587 | 0 | 2 |
| modules | node | warm | 1452000 | 1048300 | 2710000 | 1240481 | 0 | 2 |
| modules | node | warm | 1275600 | 1095500 | 1986600 | 969670 | 0 | 2 |
| modules | node | warm | 1178500 | 983100 | 1796400 | 877224 | 0 | 2 |
| modules | node | warm | 2523400 | 2523400 | 2523400 | 1889000 | 0 | 2 |
| modules | node | warm | 2049100 | 1448399 | 2849900 | 1647600 | 0 | 2 |
| modules | node | warm | 1564400 | 1214300 | 2350000 | 1195722 | 0 | 2 |
| modules | node | warm | 1557600 | 1077800 | 2818000 | 1257604 | 0 | 2 |
| modules | node | warm | 1350300 | 1046300 | 2215500 | 1034682 | 0 | 2 |
| modules | node | warm | 1338300 | 1051200 | 2073200 | 980596 | 0 | 2 |
| ops | node | warm | 1545500 | 1545500 | 1545500 | 804000 | 0 | 1 |
| ops | node | warm | 1252800 | 995100 | 2603500 | 791778 | 0 | 1 |
| ops | node | warm | 1295200 | 1080500 | 2054100 | 831181 | 0 | 1 |
| ops | node | warm | 763200 | 579700 | 1236600 | 484312 | 0 | 1 |
| ops | node | warm | 726500 | 576700 | 1172700 | 417357 | 0 | 1 |
| ops | node | warm | 709900 | 506200 | 1264600 | 430606 | 0 | 1 |
| ops | node | warm | 1622400 | 1622400 | 1622400 | 932000 | 0 | 1 |
| ops | node | warm | 1139100 | 937800 | 1297700 | 646083 | 0 | 1 |
| ops | node | warm | 1129600 | 862500 | 1517600 | 675767 | 0 | 1 |
| ops | node | warm | 714800 | 578700 | 1216000 | 452586 | 0 | 1 |
| ops | node | warm | 716300 | 576400 | 1100400 | 392971 | 0 | 1 |
| ops | node | warm | 736300 | 587800 | 1163000 | 402290 | 0 | 1 |
| ops | node | warm | 1340900 | 1340900 | 1340900 | 782000 | 0 | 1 |
| ops | node | warm | 1455600 | 1099000 | 1735100 | 1032800 | 0 | 1 |
| ops | node | warm | 1339500 | 1017300 | 1893200 | 825117 | 0 | 1 |
| ops | node | warm | 731100 | 554100 | 1284899 | 462520 | 0 | 1 |
| ops | node | warm | 683400 | 503900 | 1172000 | 416487 | 0 | 1 |
| ops | node | warm | 656100 | 494700 | 1082100 | 388366 | 0 | 1 |
| ops | node | warm | 1296100 | 1296100 | 1296100 | 794000 | 0 | 1 |
| ops | node | warm | 1159900 | 940200 | 1387000 | 699300 | 0 | 1 |
| ops | node | warm | 844200 | 712400 | 1235500 | 516578 | 0 | 1 |
| ops | node | warm | 762800 | 513200 | 1482300 | 535359 | 0 | 1 |
| ops | node | warm | 738200 | 601400 | 1151400 | 416008 | 0 | 1 |
| ops | node | warm | 685000 | 519900 | 1102100 | 390781 | 0 | 1 |
| ops | node | warm | 1347400 | 1347400 | 1347400 | 847000 | 0 | 1 |
| ops | node | warm | 2107700 | 1562900 | 3966200 | 1048667 | 0 | 1 |
| ops | node | warm | 1114200 | 728200 | 1703200 | 699290 | 0 | 1 |
| ops | node | warm | 980700 | 635400 | 1835700 | 649549 | 0 | 1 |
| ops | node | warm | 682000 | 534000 | 1184400 | 445588 | 0 | 1 |
| ops | node | warm | 705600 | 573000 | 1198900 | 475617 | 0 | 1 |
| promises | node | warm | 1886300 | 1886300 | 1886300 | 1311000 | 0 | 1 |
| promises | node | warm | 1801700 | 1500900 | 2501100 | 1197375 | 0 | 1 |
| promises | node | warm | 1009300 | 808800 | 1764300 | 725731 | 0 | 1 |
| promises | node | warm | 1125500 | 858400 | 2238000 | 842193 | 0 | 1 |
| promises | node | warm | 803700 | 615400 | 1315400 | 563354 | 0 | 1 |
| promises | node | warm | 678100 | 520500 | 1265900 | 508818 | 0 | 1 |
| promises | node | warm | 1519500 | 1519500 | 1519500 | 1029000 | 0 | 1 |
| promises | node | warm | 1487900 | 1220600 | 2393900 | 972750 | 0 | 1 |
| promises | node | warm | 1215700 | 877000 | 2030000 | 856362 | 0 | 1 |
| promises | node | warm | 980000 | 701800 | 1676900 | 692475 | 0 | 1 |
| promises | node | warm | 894900 | 603500 | 2618300 | 797400 | 0 | 1 |
| promises | node | warm | 2267300 | 2267300 | 2267300 | 1681000 | 0 | 1 |
| promises | node | warm | 1943700 | 1741200 | 3285200 | 1530000 | 0 | 1 |
| promises | node | warm | 1465000 | 943000 | 4102100 | 1333708 | 0 | 1 |
| promises | node | warm | 1375700 | 1052400 | 2339400 | 1020455 | 0 | 1 |
| promises | node | warm | 968900 | 663000 | 1873900 | 630401 | 0 | 1 |
| promises | node | warm | 839200 | 566700 | 1619800 | 654231 | 0 | 1 |
| promises | node | warm | 1854300 | 1854300 | 1854300 | 1196000 | 0 | 1 |
| promises | node | warm | 2700200 | 1489800 | 3434500 | 1614714 | 0 | 1 |
| promises | node | warm | 1290100 | 914200 | 1779500 | 894372 | 0 | 1 |
| promises | node | warm | 1020000 | 766300 | 2425800 | 835677 | 0 | 1 |
| promises | node | warm | 819900 | 599900 | 1656700 | 626603 | 0 | 1 |
| promises | node | warm | 795300 | 506100 | 1313700 | 507435 | 0 | 1 |
| promises | node | warm | 758700 | 562100 | 1499500 | 544806 | 0 | 1 |
| promises | node | warm | 1761400 | 1761400 | 1761400 | 1275000 | 0 | 1 |
| promises | node | warm | 1521000 | 1196200 | 1670100 | 900286 | 0 | 1 |
| promises | node | warm | 917700 | 806400 | 1501800 | 668410 | 0 | 1 |
| promises | node | warm | 967600 | 668800 | 2153300 | 696003 | 0 | 1 |
| promises | node | warm | 751700 | 556400 | 1730600 | 620509 | 0 | 1 |
| promises | node | warm | 799600 | 553900 | 2051400 | 649390 | 0 | 1 |
| string_methods | node | warm | 1810300 | 1810300 | 1810300 | 1169000 | 0 | 1 |
| string_methods | node | warm | 1962400 | 1523500 | 2837900 | 1338000 | 0 | 1 |
| string_methods | node | warm | 1442300 | 993900 | 2009000 | 1004071 | 0 | 1 |
| string_methods | node | warm | 1133000 | 858400 | 1952100 | 807333 | 0 | 1 |
| string_methods | node | warm | 1123900 | 801100 | 1809700 | 769779 | 0 | 1 |
| string_methods | node | warm | 1133600 | 758700 | 2099900 | 779684 | 0 | 1 |
| string_methods | node | warm | 1635500 | 1635500 | 1635500 | 979000 | 0 | 1 |
| string_methods | node | warm | 6186100 | 2000100 | 11800600 | 3927889 | 0 | 1 |
| string_methods | node | warm | 2219700 | 1361800 | 4668200 | 1564837 | 0 | 1 |
| string_methods | node | warm | 1287900 | 940300 | 2176900 | 898116 | 0 | 1 |
| string_methods | node | warm | 990300 | 761100 | 1849000 | 683506 | 0 | 1 |
| string_methods | node | warm | 1088100 | 646700 | 2056900 | 778698 | 0 | 1 |
| string_methods | node | warm | 1567200 | 1567200 | 1567200 | 1049000 | 0 | 1 |
| string_methods | node | warm | 1608900 | 1331100 | 5096900 | 1507429 | 0 | 1 |
| string_methods | node | warm | 1420200 | 957600 | 2218800 | 1003564 | 0 | 1 |
| string_methods | node | warm | 1335200 | 886900 | 2551500 | 892899 | 0 | 1 |
| string_methods | node | warm | 1029800 | 734900 | 1635700 | 680944 | 0 | 1 |
| string_methods | node | warm | 941800 | 694400 | 1694900 | 632846 | 0 | 1 |
| string_methods | node | warm | 1816700 | 1816700 | 1816700 | 1175000 | 0 | 1 |
| string_methods | node | warm | 1446800 | 1198900 | 6095300 | 2054375 | 0 | 1 |
| string_methods | node | warm | 1230100 | 882500 | 2088800 | 856917 | 0 | 1 |
| string_methods | node | warm | 1160200 | 794000 | 1819900 | 751898 | 0 | 1 |
| string_methods | node | warm | 988100 | 718100 | 1594000 | 635806 | 0 | 1 |
| string_methods | node | warm | 992400 | 730800 | 1662700 | 663730 | 0 | 1 |
| string_methods | node | warm | 6888700 | 6888700 | 6888700 | 3863000 | 0 | 1 |
| string_methods | node | warm | 1812300 | 1666200 | 2495400 | 1273167 | 0 | 1 |
| string_methods | node | warm | 1171300 | 842300 | 1895400 | 802540 | 0 | 1 |
| string_methods | node | warm | 1241600 | 829900 | 2143900 | 836471 | 0 | 1 |
| string_methods | node | warm | 836700 | 683800 | 1320000 | 546557 | 0 | 1 |
| string_methods | node | warm | 829500 | 637700 | 1285600 | 513779 | 0 | 1 |
| switch | node | warm | 1812000 | 1812000 | 1812000 | 1208000 | 0 | 1 |
| switch | node | warm | 1408200 | 1206000 | 1737200 | 915500 | 0 | 1 |
| switch | node | warm | 1575300 | 1313500 | 2385600 | 1070547 | 0 | 1 |
| switch | node | warm | 776100 | 575300 | 1290200 | 477520 | 0 | 1 |
| switch | node | warm | 674200 | 524200 | 1071400 | 416321 | 0 | 1 |
| switch | node | warm | 811000 | 587900 | 1407000 | 496734 | 0 | 1 |
| switch | node | warm | 1984300 | 1984300 | 1984300 | 1383000 | 0 | 1 |
| switch | node | warm | 1517000 | 1262600 | 2660300 | 965000 | 0 | 1 |
| switch | node | warm | 1653800 | 1211200 | 11792800 | 2549621 | 0 | 1 |
| switch | node | warm | 1622500 | 1121200 | 2528800 | 1132114 | 0 | 1 |
| switch | node | warm | 1322000 | 921100 | 2438000 | 923500 | 0 | 1 |
| switch | node | warm | 1327300 | 929700 | 5256600 | 1230933 | 0 | 1 |
| switch | node | warm | 2317000 | 2317000 | 2317000 | 1303000 | 0 | 1 |
| switch | node | warm | 2867700 | 2407500 | 2898000 | 1866000 | 0 | 1 |
| switch | node | warm | 1312200 | 939700 | 1855300 | 839000 | 0 | 1 |
| switch | node | warm | 1207900 | 959700 | 1889400 | 762410 | 0 | 1 |
| switch | node | warm | 807000 | 592000 | 1452900 | 498429 | 0 | 1 |
| switch | node | warm | 674600 | 518500 | 1046900 | 387572 | 0 | 1 |
| switch | node | warm | 645300 | 493600 | 1062100 | 381801 | 0 | 1 |
| switch | node | warm | 1988900 | 1988900 | 1988900 | 1353000 | 0 | 1 |
| switch | node | warm | 1875800 | 1405200 | 2360200 | 1171444 | 0 | 1 |
| switch | node | warm | 1185200 | 801500 | 1564400 | 722603 | 0 | 1 |
| switch | node | warm | 1164600 | 502400 | 7172200 | 1366959 | 0 | 1 |
| switch | node | warm | 2299600 | 2299600 | 2299600 | 1705000 | 0 | 1 |
| switch | node | warm | 1943500 | 1943500 | 5125200 | 3011500 | 0 | 1 |
| switch | node | warm | 2304700 | 1569200 | 13193500 | 3462000 | 0 | 1 |
| switch | node | warm | 2121800 | 1787400 | 5505800 | 1726000 | 0 | 1 |
| switch | node | warm | 1928500 | 1487600 | 4043500 | 1412782 | 0 | 1 |
| switch | node | warm | 1930100 | 1362400 | 4606500 | 1285662 | 0 | 1 |
| switch | node | warm | 1707900 | 1330100 | 3378000 | 1118668 | 0 | 1 |
| switch | node | warm | 1281900 | 813800 | 2189500 | 835486 | 0 | 1 |
| switch | node | warm | 929100 | 610400 | 1893600 | 965036 | 0 | 1 |
| throws | node | warm | 1673500 | 1673500 | 1673500 | 1052000 | 0 | 1 |
| throws | node | warm | 1298600 | 1064600 | 2174800 | 793286 | 0 | 1 |
| throws | node | warm | 1387500 | 954100 | 2223400 | 867442 | 0 | 1 |
| throws | node | warm | 1252700 | 926500 | 2819800 | 992214 | 0 | 1 |
| throws | node | warm | 1158200 | 749500 | 12137000 | 1690798 | 0 | 1 |
| throws | node | warm | 1663700 | 1663700 | 1663700 | 1072000 | 0 | 1 |
| throws | node | warm | 1901900 | 1901900 | 3614100 | 1857500 | 0 | 1 |
| throws | node | warm | 2774300 | 2544000 | 3868700 | 1714333 | 0 | 1 |
| throws | node | warm | 1197000 | 778200 | 3659000 | 708656 | 0 | 1 |
| throws | node | warm | 1029300 | 650000 | 2669400 | 833416 | 0 | 1 |
| throws | node | warm | 1346700 | 970100 | 11932800 | 1767029 | 0 | 1 |
| throws | node | warm | 1895500 | 1895500 | 1895500 | 1211000 | 0 | 1 |
| throws | node | warm | 1499500 | 1499500 | 2101000 | 1114500 | 0 | 1 |
| throws | node | warm | 2423600 | 1992700 | 8112500 | 1418000 | 0 | 1 |
| throws | node | warm | 2003800 | 1275000 | 5592300 | 1495267 | 0 | 1 |
| throws | node | warm | 970600 | 821900 | 1795100 | 674790 | 0 | 1 |
| throws | node | warm | 1042600 | 757700 | 3888100 | 903275 | 0 | 1 |
| throws | node | warm | 1010400 | 621700 | 2157800 | 805017 | 0 | 1 |
| throws | node | warm | 803800 | 613900 | 2432000 | 833732 | 0 | 1 |
| throws | node | warm | 1718600 | 1718600 | 1718600 | 1111000 | 0 | 1 |
| throws | node | warm | 1668100 | 1518200 | 1756200 | 1051667 | 0 | 1 |
| throws | node | warm | 1740100 | 1256100 | 12616500 | 2777467 | 0 | 1 |
| throws | node | warm | 984300 | 767100 | 2016700 | 752524 | 0 | 1 |
| throws | node | warm | 1207900 | 741200 | 6705700 | 1338661 | 0 | 1 |
| throws | node | warm | 1197200 | 875200 | 6436600 | 1323074 | 0 | 1 |
| throws | node | warm | 4397700 | 4397700 | 4397700 | 1124000 | 0 | 1 |
| throws | node | warm | 2997300 | 1970300 | 3186200 | 1387000 | 0 | 1 |
| throws | node | warm | 1646000 | 1277100 | 3432100 | 1300214 | 0 | 1 |
| throws | node | warm | 1338200 | 899700 | 2672100 | 953284 | 0 | 1 |
| throws | node | warm | 892100 | 593700 | 1946000 | 1032155 | 0 | 1 |
| throws | node | warm | 986500 | 729700 | 10582800 | 1657068 | 0 | 1 |
| try_catch | node | warm | 13653000 | 13653000 | 13653000 | 12949000 | 0 | 1 |
| try_catch | node | warm | 3837500 | 3837500 | 7968700 | 2491500 | 0 | 1 |
| try_catch | node | warm | 2616300 | 2504800 | 11764300 | 4769000 | 0 | 1 |
| try_catch | node | warm | 2535000 | 1585700 | 18951000 | 4313500 | 0 | 1 |
| try_catch | node | warm | 2091700 | 1673400 | 13310000 | 2760562 | 0 | 1 |
| try_catch | node | warm | 1589200 | 1028500 | 9010300 | 2237750 | 0 | 1 |
| try_catch | node | warm | 1475000 | 974600 | 9103700 | 1693053 | 0 | 1 |
| try_catch | node | warm | 1577300 | 961300 | 4188200 | 1321477 | 0 | 1 |
| try_catch | node | warm | 1254900 | 834900 | 2606200 | 875804 | 0 | 1 |
| try_catch | node | warm | 886500 | 688700 | 1435600 | 622883 | 0 | 1 |
| try_catch | node | warm | 805500 | 644400 | 1996200 | 654802 | 0 | 1 |
| try_catch | node | warm | 1964700 | 1964700 | 1964700 | 1313000 | 0 | 1 |
| try_catch | node | warm | 2168600 | 1449100 | 3323000 | 1348143 | 0 | 1 |
| try_catch | node | warm | 1285300 | 838400 | 3290100 | 1050148 | 0 | 1 |
| try_catch | node | warm | 1306500 | 840100 | 3435500 | 1055756 | 0 | 1 |
| try_catch | node | warm | 963400 | 746800 | 1575700 | 639113 | 0 | 1 |
| try_catch | node | warm | 841600 | 660500 | 1329900 | 535937 | 0 | 1 |
| try_catch | node | warm | 985900 | 783500 | 1665500 | 628752 | 0 | 1 |
| try_catch | node | warm | 1936300 | 1936300 | 1936300 | 1202000 | 0 | 1 |
| try_catch | node | warm | 1965800 | 1763800 | 2041800 | 1282250 | 0 | 1 |
| try_catch | node | warm | 2687500 | 1620400 | 4185100 | 1689900 | 0 | 1 |
| try_catch | node | warm | 1825300 | 1295400 | 3611300 | 1343250 | 0 | 1 |
| try_catch | node | warm | 1278000 | 1037700 | 2143000 | 859613 | 0 | 1 |
| try_catch | node | warm | 1217400 | 900000 | 2240800 | 821916 | 0 | 1 |
| try_catch | node | warm | 1141700 | 825200 | 2495100 | 789518 | 0 | 1 |
| try_catch | node | warm | 2273300 | 2273300 | 2273300 | 1432000 | 0 | 1 |
| try_catch | node | warm | 2080700 | 1754200 | 2185500 | 1236286 | 0 | 1 |
| try_catch | node | warm | 1292000 | 957900 | 2341000 | 914509 | 0 | 1 |
| try_catch | node | warm | 1121600 | 883800 | 1782199 | 724507 | 0 | 1 |
| try_catch | node | warm | 1049500 | 829000 | 1684600 | 651999 | 0 | 1 |
| try_catch | node | warm | 1151700 | 835500 | 2274700 | 743582 | 0 | 1 |
| try_catch | node | warm | 1606600 | 1606600 | 1606600 | 943000 | 0 | 1 |
| try_catch | node | warm | 1627400 | 1572100 | 1785000 | 1086000 | 0 | 1 |
| try_catch | node | warm | 1074100 | 817800 | 1829300 | 746469 | 0 | 1 |
| try_catch | node | warm | 917200 | 745000 | 1487400 | 606580 | 0 | 1 |
| try_catch | node | warm | 841300 | 663900 | 1698600 | 671829 | 0 | 1 |
| type_erasure | node | warm | 1847400 | 1847400 | 1847400 | 1364000 | 0 | 1 |
| type_erasure | node | warm | 1410500 | 1224800 | 3031300 | 1036778 | 0 | 1 |
| type_erasure | node | warm | 1339100 | 960100 | 2834984 | 891128 | 0 | 1 |
| type_erasure | node | warm | 1017295 | 812195 | 1631091 | 626325 | 0 | 1 |
| type_erasure | node | warm | 861795 | 638796 | 1408792 | 534223 | 0 | 1 |
| type_erasure | node | warm | 747596 | 574096 | 1351492 | 481598 | 0 | 1 |
| type_erasure | node | warm | 1859500 | 1859500 | 1859500 | 1242000 | 0 | 1 |
| type_erasure | node | warm | 1458000 | 984200 | 1770100 | 887100 | 0 | 1 |
| type_erasure | node | warm | 1008000 | 726200 | 1684200 | 648453 | 0 | 1 |
| type_erasure | node | warm | 1063400 | 662400 | 1799500 | 643189 | 0 | 1 |
| type_erasure | node | warm | 864400 | 673600 | 1850200 | 579365 | 0 | 1 |
| type_erasure | node | warm | 1648900 | 1648900 | 1648900 | 1138000 | 0 | 1 |
| type_erasure | node | warm | 1885000 | 1665300 | 2540800 | 1174375 | 0 | 1 |
| type_erasure | node | warm | 993400 | 745000 | 2005300 | 668409 | 0 | 1 |
| type_erasure | node | warm | 812700 | 631700 | 1279600 | 508865 | 0 | 1 |
| type_erasure | node | warm | 778500 | 600600 | 1280700 | 488608 | 0 | 1 |
| type_erasure | node | warm | 715400 | 561800 | 1211100 | 445960 | 0 | 1 |
| type_erasure | node | warm | 1749200 | 1749200 | 1749200 | 1170000 | 0 | 1 |
| type_erasure | node | warm | 1462401 | 1256900 | 2413300 | 917222 | 0 | 1 |
| type_erasure | node | warm | 1637601 | 1129600 | 2687701 | 1013356 | 0 | 1 |
| type_erasure | node | warm | 1434100 | 1116301 | 2275201 | 933476 | 0 | 1 |
| type_erasure | node | warm | 1340900 | 978201 | 3137201 | 975568 | 0 | 1 |
| type_erasure | node | warm | 2542001 | 2542001 | 2542001 | 1668000 | 0 | 1 |
| type_erasure | node | warm | 2324101 | 1843800 | 9624803 | 1817833 | 0 | 1 |
| type_erasure | node | warm | 1134900 | 875000 | 1887701 | 778355 | 0 | 1 |
| type_erasure | node | warm | 1065501 | 695201 | 1773600 | 663661 | 0 | 1 |
| type_erasure | node | warm | 1061200 | 744500 | 1630201 | 622512 | 0 | 1 |
| type_erasure | node | warm | 1157701 | 766500 | 2540300 | 848801 | 0 | 1 |
| utilities | node | warm | 2722001 | 2722001 | 2722001 | 1857000 | 0 | 1 |
| utilities | node | warm | 1666000 | 1559101 | 2040201 | 1117667 | 0 | 1 |
| utilities | node | warm | 1662400 | 1213300 | 2765301 | 1165550 | 0 | 1 |
| utilities | node | warm | 1399201 | 1019001 | 2605100 | 976075 | 0 | 1 |
| utilities | node | warm | 1653400 | 1193500 | 5763902 | 1476765 | 0 | 1 |
| utilities | node | warm | 2964702 | 2964702 | 2964702 | 2095000 | 0 | 1 |
| utilities | node | warm | 2279602 | 2279602 | 8357305 | 1460500 | 0 | 1 |
| utilities | node | warm | 2219901 | 1822401 | 4313602 | 1551429 | 0 | 1 |
| utilities | node | warm | 1042301 | 890300 | 1756601 | 770395 | 0 | 1 |
| utilities | node | warm | 1375501 | 1046800 | 2314902 | 993127 | 0 | 1 |
| utilities | node | warm | 1199700 | 841601 | 3131602 | 1042411 | 0 | 1 |
| utilities | node | warm | 2054401 | 2054401 | 2054401 | 1379000 | 0 | 1 |
| utilities | node | warm | 1508901 | 1345300 | 2194502 | 1057714 | 0 | 1 |
| utilities | node | warm | 1053000 | 846600 | 1482401 | 719804 | 0 | 1 |
| utilities | node | warm | 1012601 | 774600 | 1482601 | 598858 | 0 | 1 |
| utilities | node | warm | 739700 | 569101 | 1421000 | 549593 | 0 | 1 |
| utilities | node | warm | 1852902 | 1852902 | 1852902 | 1242000 | 0 | 1 |
| utilities | node | warm | 1665401 | 1099401 | 4959203 | 1310111 | 0 | 1 |
| utilities | node | warm | 1156700 | 804800 | 2126602 | 835093 | 0 | 1 |
| utilities | node | warm | 826600 | 683601 | 1236500 | 496462 | 0 | 1 |
| utilities | node | warm | 770201 | 583500 | 1265500 | 470206 | 0 | 1 |
| utilities | node | warm | 2249202 | 2249202 | 2249202 | 1590000 | 0 | 1 |
| utilities | node | warm | 2195102 | 1920701 | 13210708 | 3125444 | 0 | 1 |
| utilities | node | warm | 908601 | 642301 | 1363401 | 584245 | 0 | 1 |
| utilities | node | warm | 784201 | 628300 | 1239201 | 479860 | 0 | 1 |
| utilities | node | warm | 785600 | 632101 | 1191701 | 452334 | 0 | 1 |
| utilities | node | warm | 754200 | 581100 | 1183300 | 444720 | 0 | 1 |
| apis | go | warm | 3815601 | 3815601 | 3815601 | 0 | 0 | 0 |
| apis | go | warm | 3674101 | 3254401 | 4759202 | 0 | 0 | 0 |
| apis | go | warm | 3577601 | 3071201 | 5222202 | 0 | 0 | 0 |
| apis | go | warm | 5380902 | 5380902 | 5380902 | 0 | 0 | 0 |
| apis | go | warm | 3490601 | 3109800 | 4303301 | 0 | 0 | 0 |
| apis | go | warm | 3423901 | 3059400 | 4049902 | 0 | 0 | 0 |
| apis | go | warm | 3146201 | 3146201 | 3146201 | 0 | 0 | 0 |
| apis | go | warm | 3651401 | 3156501 | 4964101 | 0 | 0 | 0 |
| apis | go | warm | 3593401 | 3165701 | 5043001 | 0 | 0 | 0 |
| apis | go | warm | 3183001 | 3183001 | 3183001 | 0 | 0 | 0 |
| apis | go | warm | 3393201 | 3062601 | 3970301 | 0 | 0 | 0 |
| apis | go | warm | 3534402 | 3155002 | 4174201 | 0 | 0 | 0 |
| apis | go | warm | 3241002 | 3241002 | 3241002 | 0 | 0 | 0 |
| apis | go | warm | 3466702 | 3134102 | 4001502 | 0 | 0 | 0 |
| apis | go | warm | 3552302 | 3098502 | 4577403 | 0 | 0 | 0 |
| array_methods | go | warm | 3804602 | 3804602 | 3804602 | 0 | 0 | 0 |
| array_methods | go | warm | 3716502 | 3291002 | 4255203 | 0 | 0 | 0 |
| array_methods | go | warm | 3732503 | 3350002 | 4527803 | 0 | 0 | 0 |
| array_methods | go | warm | 4109203 | 4109203 | 4109203 | 0 | 0 | 0 |
| array_methods | go | warm | 3520402 | 3147802 | 4594803 | 0 | 0 | 0 |
| array_methods | go | warm | 3716302 | 3195602 | 4689103 | 0 | 0 | 0 |
| array_methods | go | warm | 4331203 | 4331203 | 4331203 | 0 | 0 | 0 |
| array_methods | go | warm | 4356802 | 3883902 | 5452603 | 0 | 0 | 0 |
| array_methods | go | warm | 3684203 | 3107002 | 5792404 | 0 | 0 | 0 |
| array_methods | go | warm | 3266802 | 3266802 | 3266802 | 0 | 0 | 0 |
| array_methods | go | warm | 3537602 | 3192802 | 4671503 | 0 | 0 | 0 |
| array_methods | go | warm | 3527801 | 3193901 | 5067703 | 0 | 0 | 0 |
| array_methods | go | warm | 3345801 | 3345801 | 3345801 | 0 | 0 | 0 |
| array_methods | go | warm | 3382201 | 3110501 | 3835401 | 0 | 0 | 0 |
| array_methods | go | warm | 3800101 | 3238401 | 4667901 | 0 | 0 | 0 |
| async | go | warm | 3928001 | 3928001 | 3928001 | 0 | 0 | 0 |
| async | go | warm | 3716601 | 3364601 | 4229801 | 0 | 0 | 0 |
| async | go | warm | 3845301 | 3423602 | 5271102 | 0 | 0 | 0 |
| async | go | warm | 3655401 | 3655401 | 3655401 | 0 | 0 | 0 |
| async | go | warm | 3832201 | 3448901 | 4406901 | 0 | 0 | 0 |
| async | go | warm | 3754601 | 3409801 | 4676802 | 0 | 0 | 0 |
| async | go | warm | 3604901 | 3604901 | 3604901 | 0 | 0 | 0 |
| async | go | warm | 3698401 | 3380801 | 4424801 | 0 | 0 | 0 |
| async | go | warm | 5442401 | 3903701 | 8042703 | 0 | 0 | 0 |
| async | go | warm | 7085302 | 7085302 | 7085302 | 0 | 0 | 0 |
| async | go | warm | 5194300 | 4294000 | 6559000 | 0 | 0 | 0 |
| async | go | warm | 3963800 | 3461500 | 4900300 | 0 | 0 | 0 |
| async | go | warm | 3935500 | 3463600 | 5433200 | 0 | 0 | 0 |
| async | go | warm | 3852600 | 3852600 | 3852600 | 0 | 0 | 0 |
| async | go | warm | 3771700 | 3382300 | 4644000 | 0 | 0 | 0 |
| async | go | warm | 3742400 | 3366500 | 4421600 | 0 | 0 | 0 |
| for_of | go | warm | 3894800 | 3894800 | 3894800 | 0 | 0 | 0 |
| for_of | go | warm | 4100601 | 3292000 | 5381600 | 0 | 0 | 0 |
| for_of | go | warm | 4160900 | 3332200 | 5807100 | 0 | 0 | 0 |
| for_of | go | warm | 3379500 | 3379500 | 3379500 | 0 | 0 | 0 |
| for_of | go | warm | 3419400 | 3120300 | 3788300 | 0 | 0 | 0 |
| for_of | go | warm | 3460400 | 3193600 | 4615900 | 0 | 0 | 0 |
| for_of | go | warm | 3878600 | 3878600 | 3878600 | 0 | 0 | 0 |
| for_of | go | warm | 3562300 | 3170600 | 4616900 | 0 | 0 | 0 |
| for_of | go | warm | 3496200 | 3197800 | 4813100 | 0 | 0 | 0 |
| for_of | go | warm | 2995601 | 2995601 | 2995601 | 0 | 0 | 0 |
| for_of | go | warm | 3361500 | 3124600 | 4007900 | 0 | 0 | 0 |
| for_of | go | warm | 3481201 | 3206201 | 4672500 | 0 | 0 | 0 |
| for_of | go | warm | 3306701 | 3306701 | 3306701 | 0 | 0 | 0 |
| for_of | go | warm | 3570300 | 3127401 | 4522601 | 0 | 0 | 0 |
| for_of | go | warm | 3481601 | 3162101 | 5126601 | 0 | 0 | 0 |
| generics | go | warm | 3469801 | 3469801 | 3469801 | 0 | 0 | 0 |
| generics | go | warm | 3368100 | 2955800 | 5266500 | 0 | 0 | 0 |
| generics | go | warm | 3442001 | 3107000 | 5643201 | 0 | 0 | 0 |
| generics | go | warm | 3301500 | 3301500 | 3301500 | 0 | 0 | 0 |
| generics | go | warm | 3426301 | 3125800 | 4104700 | 0 | 0 | 0 |
| generics | go | warm | 3549700 | 3084800 | 4513700 | 0 | 0 | 0 |
| generics | go | warm | 3135100 | 3135100 | 3135100 | 0 | 0 | 0 |
| generics | go | warm | 3552500 | 3218900 | 4272601 | 0 | 0 | 0 |
| generics | go | warm | 3467901 | 3080000 | 4032801 | 0 | 0 | 0 |
| generics | go | warm | 3309500 | 3309500 | 3309500 | 0 | 0 | 0 |
| generics | go | warm | 3487901 | 3116700 | 4104401 | 0 | 0 | 0 |
| generics | go | warm | 3531701 | 3097600 | 4553000 | 0 | 0 | 0 |
| generics | go | warm | 2961800 | 2961800 | 2961800 | 0 | 0 | 0 |
| generics | go | warm | 3671300 | 3316500 | 4486801 | 0 | 0 | 0 |
| generics | go | warm | 4489401 | 3644600 | 9377201 | 0 | 0 | 0 |
| microtasks | go | warm | 4091301 | 4091301 | 4091301 | 0 | 0 | 0 |
| microtasks | go | warm | 3504600 | 3151300 | 4675001 | 0 | 0 | 0 |
| microtasks | go | warm | 3302301 | 2958300 | 4392501 | 0 | 0 | 0 |
| microtasks | go | warm | 3418600 | 3418600 | 3418600 | 0 | 0 | 0 |
| microtasks | go | warm | 3240401 | 2923700 | 3901701 | 0 | 0 | 0 |
| microtasks | go | warm | 3641201 | 3090301 | 4465401 | 0 | 0 | 0 |
| microtasks | go | warm | 3964100 | 3964100 | 3964100 | 0 | 0 | 0 |
| microtasks | go | warm | 3713201 | 3108300 | 4644901 | 0 | 0 | 0 |
| microtasks | go | warm | 3853301 | 3188901 | 5221001 | 0 | 0 | 0 |
| microtasks | go | warm | 4947501 | 4947501 | 4947501 | 0 | 0 | 0 |
| microtasks | go | warm | 3875400 | 3058301 | 5994101 | 0 | 0 | 0 |
| microtasks | go | warm | 3141000 | 2913500 | 3772701 | 0 | 0 | 0 |
| microtasks | go | warm | 3382901 | 3007800 | 4456801 | 0 | 0 | 0 |
| microtasks | go | warm | 3159700 | 3159700 | 3159700 | 0 | 0 | 0 |
| microtasks | go | warm | 3138500 | 2911000 | 3647600 | 0 | 0 | 0 |
| microtasks | go | warm | 3377000 | 3008500 | 3944800 | 0 | 0 | 0 |
| modules | go | warm | 3601100 | 3601100 | 3601100 | 0 | 0 | 0 |
| modules | go | warm | 3361200 | 3030300 | 3802700 | 0 | 0 | 0 |
| modules | go | warm | 3509201 | 3102100 | 4679400 | 0 | 0 | 0 |
| modules | go | warm | 5130001 | 5130001 | 5130001 | 0 | 0 | 0 |
| modules | go | warm | 3319300 | 2975900 | 4232601 | 0 | 0 | 0 |
| modules | go | warm | 3374301 | 3036101 | 3991700 | 0 | 0 | 0 |
| modules | go | warm | 3550001 | 3550001 | 3550001 | 0 | 0 | 0 |
| modules | go | warm | 3562201 | 3278200 | 4132500 | 0 | 0 | 0 |
| modules | go | warm | 3670301 | 3257400 | 4524901 | 0 | 0 | 0 |
| modules | go | warm | 5097200 | 5097200 | 5097200 | 0 | 0 | 0 |
| modules | go | warm | 3839500 | 3292000 | 4854901 | 0 | 0 | 0 |
| modules | go | warm | 3509001 | 3069900 | 4293201 | 0 | 0 | 0 |
| modules | go | warm | 3030600 | 3030600 | 3030600 | 0 | 0 | 0 |
| modules | go | warm | 3241901 | 2944501 | 4215001 | 0 | 0 | 0 |
| modules | go | warm | 3342100 | 2936501 | 3947000 | 0 | 0 | 0 |
| ops | go | warm | 3538401 | 3538401 | 3538401 | 0 | 0 | 0 |
| ops | go | warm | 4341601 | 3352001 | 5412501 | 0 | 0 | 0 |
| ops | go | warm | 3456701 | 3098901 | 4131001 | 0 | 0 | 0 |
| ops | go | warm | 3562998 | 3037200 | 4859100 | 0 | 0 | 0 |
| ops | go | warm | 3619198 | 3619198 | 3619198 | 0 | 0 | 0 |
| ops | go | warm | 3612197 | 3267098 | 4283397 | 0 | 0 | 0 |
| ops | go | warm | 3564298 | 3139498 | 4764797 | 0 | 0 | 0 |
| ops | go | warm | 3571398 | 3571398 | 3571398 | 0 | 0 | 0 |
| ops | go | warm | 3395098 | 3068999 | 4091497 | 0 | 0 | 0 |
| ops | go | warm | 3244498 | 2969298 | 3933398 | 0 | 0 | 0 |
| ops | go | warm | 3377998 | 3377998 | 3377998 | 0 | 0 | 0 |
| ops | go | warm | 3590298 | 3229298 | 4272197 | 0 | 0 | 0 |
| ops | go | warm | 3619398 | 3147600 | 4872997 | 0 | 0 | 0 |
| ops | go | warm | 3450800 | 3450800 | 3450800 | 0 | 0 | 0 |
| ops | go | warm | 3269100 | 2983900 | 3882200 | 0 | 0 | 0 |
| ops | go | warm | 3532200 | 3132100 | 4627500 | 0 | 0 | 0 |
| promises | go | warm | 3623701 | 3623701 | 3623701 | 0 | 0 | 0 |
| promises | go | warm | 3191701 | 2926700 | 3678100 | 0 | 0 | 0 |
| promises | go | warm | 3314900 | 2995600 | 4469500 | 0 | 0 | 0 |
| promises | go | warm | 3626000 | 3626000 | 3626000 | 0 | 0 | 0 |
| promises | go | warm | 3259700 | 2977100 | 3615701 | 0 | 0 | 0 |
| promises | go | warm | 3493300 | 3175900 | 4089900 | 0 | 0 | 0 |
| promises | go | warm | 3493900 | 3493900 | 3493900 | 0 | 0 | 0 |
| promises | go | warm | 3453800 | 3109300 | 4134000 | 0 | 0 | 0 |
| promises | go | warm | 3564200 | 3086500 | 4714800 | 0 | 0 | 0 |
| promises | go | warm | 3868000 | 3868000 | 3868000 | 0 | 0 | 0 |
| promises | go | warm | 3319900 | 2991200 | 3902300 | 0 | 0 | 0 |
| promises | go | warm | 3456501 | 3106200 | 4216300 | 0 | 0 | 0 |
| promises | go | warm | 3489500 | 3489500 | 3489500 | 0 | 0 | 0 |
| promises | go | warm | 3404800 | 3101500 | 3946800 | 0 | 0 | 0 |
| promises | go | warm | 3528501 | 3153900 | 4578200 | 0 | 0 | 0 |
| string_methods | go | warm | 6108100 | 6108100 | 6108100 | 0 | 0 | 0 |
| string_methods | go | warm | 3786801 | 3409800 | 4294000 | 0 | 0 | 0 |
| string_methods | go | warm | 3550800 | 3152000 | 4268300 | 0 | 0 | 0 |
| string_methods | go | warm | 3441199 | 3441199 | 3441199 | 0 | 0 | 0 |
| string_methods | go | warm | 3798900 | 3317200 | 5484300 | 0 | 0 | 0 |
| string_methods | go | warm | 3785000 | 3185700 | 5592300 | 0 | 0 | 0 |
| string_methods | go | warm | 4378100 | 4378100 | 4378100 | 0 | 0 | 0 |
| string_methods | go | warm | 3422500 | 3127600 | 3904600 | 0 | 0 | 0 |
| string_methods | go | warm | 3416000 | 3090400 | 4006600 | 0 | 0 | 0 |
| string_methods | go | warm | 4025300 | 4025300 | 4025300 | 0 | 0 | 0 |
| string_methods | go | warm | 3719100 | 3371500 | 4325400 | 0 | 0 | 0 |
| string_methods | go | warm | 3750800 | 3303200 | 4857200 | 0 | 0 | 0 |
| string_methods | go | warm | 3975700 | 3975700 | 3975700 | 0 | 0 | 0 |
| string_methods | go | warm | 3665400 | 3327200 | 4239300 | 0 | 0 | 0 |
| string_methods | go | warm | 3695700 | 3296100 | 4412900 | 0 | 0 | 0 |
| switch | go | warm | 3605100 | 3605100 | 3605100 | 0 | 0 | 0 |
| switch | go | warm | 3651500 | 3177300 | 4550800 | 0 | 0 | 0 |
| switch | go | warm | 3505500 | 3099700 | 4601999 | 0 | 0 | 0 |
| switch | go | warm | 3552099 | 3552099 | 3552099 | 0 | 0 | 0 |
| switch | go | warm | 3334300 | 3018500 | 3889100 | 0 | 0 | 0 |
| switch | go | warm | 3356500 | 3051999 | 3930999 | 0 | 0 | 0 |
| switch | go | warm | 3665299 | 3665299 | 3665299 | 0 | 0 | 0 |
| switch | go | warm | 3427999 | 3096000 | 3883099 | 0 | 0 | 0 |
| switch | go | warm | 3392900 | 3001600 | 4580600 | 0 | 0 | 0 |
| switch | go | warm | 4461300 | 4461300 | 4461300 | 0 | 0 | 0 |
| switch | go | warm | 3360500 | 2966900 | 4326299 | 0 | 0 | 0 |
| switch | go | warm | 3486300 | 3149500 | 4046199 | 0 | 0 | 0 |
| switch | go | warm | 4548800 | 4548800 | 4548800 | 0 | 0 | 0 |
| switch | go | warm | 3425100 | 3035999 | 4086999 | 0 | 0 | 0 |
| switch | go | warm | 3413199 | 3110600 | 4368399 | 0 | 0 | 0 |
| throws | go | warm | 3717700 | 3717700 | 3717700 | 0 | 0 | 0 |
| throws | go | warm | 3619999 | 3061200 | 5180700 | 0 | 0 | 0 |
| throws | go | warm | 3431799 | 3059599 | 4213000 | 0 | 0 | 0 |
| throws | go | warm | 3309800 | 3309800 | 3309800 | 0 | 0 | 0 |
| throws | go | warm | 3158100 | 2958000 | 3878500 | 0 | 0 | 0 |
| throws | go | warm | 4044899 | 3072200 | 7217199 | 0 | 0 | 0 |
| throws | go | warm | 9450098 | 9450098 | 9450098 | 0 | 0 | 0 |
| throws | go | warm | 3753300 | 3264100 | 6315399 | 0 | 0 | 0 |
| throws | go | warm | 3452400 | 3020800 | 4352299 | 0 | 0 | 0 |
| throws | go | warm | 3253799 | 2961199 | 3792800 | 0 | 0 | 0 |
| throws | go | warm | 3976000 | 3976000 | 3976000 | 0 | 0 | 0 |
| throws | go | warm | 3460899 | 3053900 | 3987999 | 0 | 0 | 0 |
| throws | go | warm | 3405299 | 2989399 | 4630700 | 0 | 0 | 0 |
| throws | go | warm | 3153299 | 3153299 | 3153299 | 0 | 0 | 0 |
| throws | go | warm | 3255100 | 2956099 | 3886499 | 0 | 0 | 0 |
| throws | go | warm | 3517299 | 3192299 | 4270799 | 0 | 0 | 0 |
| try_catch | go | warm | 4181199 | 4181199 | 4181199 | 0 | 0 | 0 |
| try_catch | go | warm | 3629599 | 3267099 | 4375300 | 0 | 0 | 0 |
| try_catch | go | warm | 3727700 | 3207900 | 5013100 | 0 | 0 | 0 |
| try_catch | go | warm | 3826400 | 3826400 | 3826400 | 0 | 0 | 0 |
| try_catch | go | warm | 3428900 | 3147700 | 3996799 | 0 | 0 | 0 |
| try_catch | go | warm | 3623199 | 3245800 | 4349700 | 0 | 0 | 0 |
| try_catch | go | warm | 3711300 | 3711300 | 3711300 | 0 | 0 | 0 |
| try_catch | go | warm | 3668300 | 3270400 | 4223399 | 0 | 0 | 0 |
| try_catch | go | warm | 3858700 | 3325799 | 4846400 | 0 | 0 | 0 |
| try_catch | go | warm | 4345600 | 4345600 | 4345600 | 0 | 0 | 0 |
| try_catch | go | warm | 4127499 | 3617000 | 4768900 | 0 | 0 | 0 |
| try_catch | go | warm | 3500800 | 3135000 | 4494200 | 0 | 0 | 0 |
| try_catch | go | warm | 3651700 | 3651700 | 3651700 | 0 | 0 | 0 |
| try_catch | go | warm | 3899400 | 3327300 | 4479200 | 0 | 0 | 0 |
| try_catch | go | warm | 3588200 | 3136200 | 5110900 | 0 | 0 | 0 |
| type_erasure | go | warm | 3469600 | 3469600 | 3469600 | 0 | 0 | 0 |
| type_erasure | go | warm | 3221500 | 2966000 | 3902500 | 0 | 0 | 0 |
| type_erasure | go | warm | 3294800 | 2998600 | 3853900 | 0 | 0 | 0 |
| type_erasure | go | warm | 3799600 | 3799600 | 3799600 | 0 | 0 | 0 |
| type_erasure | go | warm | 3463400 | 3141800 | 3926200 | 0 | 0 | 0 |
| type_erasure | go | warm | 3469400 | 2984200 | 4580900 | 0 | 0 | 0 |
| type_erasure | go | warm | 3524200 | 3524200 | 3524200 | 0 | 0 | 0 |
| type_erasure | go | warm | 3478800 | 3197900 | 3992800 | 0 | 0 | 0 |
| type_erasure | go | warm | 3648900 | 3133000 | 4668100 | 0 | 0 | 0 |
| type_erasure | go | warm | 3490200 | 3490200 | 3490200 | 0 | 0 | 0 |
| type_erasure | go | warm | 3232500 | 2946501 | 3727000 | 0 | 0 | 0 |
| type_erasure | go | warm | 3496000 | 3025000 | 4940500 | 0 | 0 | 0 |
| type_erasure | go | warm | 5625000 | 5625000 | 5625000 | 0 | 0 | 0 |
| type_erasure | go | warm | 4763200 | 3877400 | 6612601 | 0 | 0 | 0 |
| type_erasure | go | warm | 3776300 | 3115800 | 5834800 | 0 | 0 | 0 |
| type_erasure | go | warm | 3264799 | 2956700 | 3906199 | 0 | 0 | 0 |
| type_erasure | go | warm | 3762298 | 3075699 | 5085399 | 0 | 0 | 0 |
| utilities | go | warm | 3806699 | 3806699 | 3806699 | 0 | 0 | 0 |
| utilities | go | warm | 3999698 | 3614199 | 4615498 | 0 | 0 | 0 |
| utilities | go | warm | 4177099 | 3726399 | 5713698 | 0 | 0 | 0 |
| utilities | go | warm | 12358496 | 12358496 | 12358496 | 0 | 0 | 0 |
| utilities | go | warm | 4620499 | 3367099 | 5944098 | 0 | 0 | 0 |
| utilities | go | warm | 3447999 | 3106099 | 4464699 | 0 | 0 | 0 |
| utilities | go | warm | 3642099 | 3250399 | 4358099 | 0 | 0 | 0 |
| utilities | go | warm | 4353198 | 4353198 | 4353198 | 0 | 0 | 0 |
| utilities | go | warm | 3767099 | 3195599 | 4843099 | 0 | 0 | 0 |
| utilities | go | warm | 3719100 | 3179500 | 4919900 | 0 | 0 | 0 |
| utilities | go | warm | 4201400 | 4201400 | 4201400 | 0 | 0 | 0 |
| utilities | go | warm | 3525400 | 3173100 | 4163600 | 0 | 0 | 0 |
| utilities | go | warm | 3582000 | 3185500 | 4239700 | 0 | 0 | 0 |
| utilities | go | warm | 3757200 | 3757200 | 3757200 | 0 | 0 | 0 |
| utilities | go | warm | 3560400 | 3262200 | 3946100 | 0 | 0 | 0 |
| utilities | go | warm | 4190400 | 3388900 | 6064300 | 0 | 0 | 0 |
| fib | node | warm-scaled | 45478901 | 0 | 0 | 0 | 87303 | 2 |
| fib | node | warm-scaled | 37678500 | 0 | 0 | 0 | 72067 | 2 |
| fib | node | warm-scaled | 37704500 | 0 | 0 | 0 | 72657 | 2 |
| fib | node | warm-scaled | 36271600 | 0 | 0 | 0 | 69859 | 2 |
| fib | node | warm-scaled | 39520101 | 0 | 0 | 0 | 72708 | 2 |
| fib | node | warm-scaled | 38567501 | 0 | 0 | 0 | 73789 | 2 |
| fib | node | warm-scaled | 37417301 | 0 | 0 | 0 | 71944 | 2 |
| fib | node | warm-scaled | 36473600 | 0 | 0 | 0 | 70162 | 2 |
| fib | node | warm-scaled | 36780501 | 0 | 0 | 0 | 70683 | 2 |
| fib | node | warm-scaled | 36680501 | 0 | 0 | 0 | 69447 | 2 |
| fib | node | warm-scaled | 35615101 | 0 | 0 | 0 | 67853 | 2 |
| fib | node | warm-scaled | 35936601 | 0 | 0 | 0 | 68713 | 2 |
| fib | node | warm-scaled | 35717601 | 0 | 0 | 0 | 68638 | 2 |
| fib | node | warm-scaled | 36894401 | 0 | 0 | 0 | 70469 | 2 |
| fib | node | warm-scaled | 41324501 | 0 | 0 | 0 | 79195 | 2 |
| fib | node | warm-scaled | 37217500 | 0 | 0 | 0 | 71395 | 2 |
| fib | node | warm-scaled | 36349901 | 0 | 0 | 0 | 69667 | 2 |
| fib | node | warm-scaled | 35877601 | 0 | 0 | 0 | 68919 | 2 |
| fib | node | warm-scaled | 56476802 | 0 | 0 | 0 | 107586 | 2 |
| fib | node | warm-scaled | 36506902 | 0 | 0 | 0 | 69665 | 2 |
| fib | node | warm-scaled | 35755402 | 0 | 0 | 0 | 68330 | 2 |
| fib | node | warm-scaled | 35852602 | 0 | 0 | 0 | 69050 | 2 |
| array | node | warm-scaled | 1514500 | 0 | 0 | 0 | -169 | 2 |
| array | node | warm-scaled | 1057300 | 0 | 0 | 0 | -569 | 2 |
| array | node | warm-scaled | 951500 | 0 | 0 | 0 | -78 | 2 |
| array | node | warm-scaled | 772700 | 0 | 0 | 0 | -180 | 2 |
| array | node | warm-scaled | 782300 | 0 | 0 | 0 | -60 | 2 |
| array | node | warm-scaled | 721600 | 0 | 0 | 0 | -186 | 2 |
| array | node | warm-scaled | 1416800 | 0 | 0 | 0 | 240 | 2 |
| array | node | warm-scaled | 1090601 | 0 | 0 | 0 | -382 | 2 |
| array | node | warm-scaled | 995600 | 0 | 0 | 0 | -47 | 2 |
| array | node | warm-scaled | 992600 | 0 | 0 | 0 | -376 | 2 |
| array | node | warm-scaled | 2976201 | 0 | 0 | 0 | 1434 | 2 |
| array | node | warm-scaled | 1237500 | 0 | 0 | 0 | 120 | 2 |
| array | node | warm-scaled | 1070900 | 0 | 0 | 0 | -287 | 2 |
| array | node | warm-scaled | 1001700 | 0 | 0 | 0 | 275 | 2 |
| array | node | warm-scaled | 762200 | 0 | 0 | 0 | -88 | 2 |
| array | node | warm-scaled | 739700 | 0 | 0 | 0 | -553 | 2 |
| array | node | warm-scaled | 1500400 | 0 | 0 | 0 | 101 | 2 |
| array | node | warm-scaled | 917600 | 0 | 0 | 0 | -537 | 2 |
| array | node | warm-scaled | 1040400 | 0 | 0 | 0 | 259 | 2 |
| array | node | warm-scaled | 831800 | 0 | 0 | 0 | 101 | 2 |
| array | node | warm-scaled | 830900 | 0 | 0 | 0 | 26 | 2 |
| array | node | warm-scaled | 1463000 | 0 | 0 | 0 | -459 | 2 |
| array | node | warm-scaled | 1332300 | 0 | 0 | 0 | 229 | 2 |
| array | node | warm-scaled | 909900 | 0 | 0 | 0 | 153 | 2 |
| array | node | warm-scaled | 834800 | 0 | 0 | 0 | -102 | 2 |
| array | node | warm-scaled | 709500 | 0 | 0 | 0 | -325 | 2 |
| string | node | warm-scaled | 1861100 | 0 | 0 | 0 | 966 | 2 |
| string | node | warm-scaled | 1663400 | 0 | 0 | 0 | 743 | 2 |
| string | node | warm-scaled | 1436300 | 0 | 0 | 0 | 1115 | 2 |
| string | node | warm-scaled | 1416600 | 0 | 0 | 0 | 1111 | 2 |
| string | node | warm-scaled | 1198400 | 0 | 0 | 0 | 705 | 2 |
| string | node | warm-scaled | 1920600 | 0 | 0 | 0 | 960 | 2 |
| string | node | warm-scaled | 1574800 | 0 | 0 | 0 | 583 | 2 |
| string | node | warm-scaled | 1338400 | 0 | 0 | 0 | 735 | 2 |
| string | node | warm-scaled | 1630200 | 0 | 0 | 0 | 1737 | 2 |
| string | node | warm-scaled | 1994300 | 0 | 0 | 0 | 902 | 2 |
| string | node | warm-scaled | 3049600 | 0 | 0 | 0 | 3298 | 2 |
| string | node | warm-scaled | 1950600 | 0 | 0 | 0 | 399 | 2 |
| string | node | warm-scaled | 2361900 | 0 | 0 | 0 | 2262 | 2 |
| string | node | warm-scaled | 1312200 | 0 | 0 | 0 | 518 | 2 |
| string | node | warm-scaled | 1244200 | 0 | 0 | 0 | 270 | 2 |
| string | node | warm-scaled | 1161600 | 0 | 0 | 0 | 897 | 2 |
| string | node | warm-scaled | 1923600 | 0 | 0 | 0 | -734 | 2 |
| string | node | warm-scaled | 1641700 | 0 | 0 | 0 | -211 | 2 |
| string | node | warm-scaled | 1482000 | 0 | 0 | 0 | 1059 | 2 |
| string | node | warm-scaled | 1346500 | 0 | 0 | 0 | 1171 | 2 |
| string | node | warm-scaled | 1129100 | 0 | 0 | 0 | 336 | 2 |
| string | node | warm-scaled | 2381700 | 0 | 0 | 0 | 553 | 2 |
| string | node | warm-scaled | 1662100 | 0 | 0 | 0 | 451 | 2 |
| string | node | warm-scaled | 1660400 | 0 | 0 | 0 | 1370 | 2 |
| string | node | warm-scaled | 1202700 | 0 | 0 | 0 | 912 | 2 |
| string | node | warm-scaled | 1364600 | 0 | 0 | 0 | 1267 | 2 |
| json | node | warm-scaled | 5337199 | 0 | 0 | 0 | 7844 | 2 |
| json | node | warm-scaled | 3949999 | 0 | 0 | 0 | 5371 | 2 |
| json | node | warm-scaled | 3919400 | 0 | 0 | 0 | 5898 | 2 |
| json | node | warm-scaled | 3786900 | 0 | 0 | 0 | 5750 | 2 |
| json | node | warm-scaled | 3824900 | 0 | 0 | 0 | 5801 | 2 |
| json | node | warm-scaled | 7008300 | 0 | 0 | 0 | 9032 | 2 |
| json | node | warm-scaled | 4043600 | 0 | 0 | 0 | 5011 | 2 |
| json | node | warm-scaled | 3896900 | 0 | 0 | 0 | 5679 | 2 |
| json | node | warm-scaled | 3833500 | 0 | 0 | 0 | 5765 | 2 |
| json | node | warm-scaled | 3887600 | 0 | 0 | 0 | 6091 | 2 |
| json | node | warm-scaled | 5464800 | 0 | 0 | 0 | 7766 | 2 |
| json | node | warm-scaled | 4029100 | 0 | 0 | 0 | 5211 | 2 |
| json | node | warm-scaled | 4535500 | 0 | 0 | 0 | 6570 | 2 |
| json | node | warm-scaled | 3890500 | 0 | 0 | 0 | 5826 | 2 |
| json | node | warm-scaled | 3855500 | 0 | 0 | 0 | 5849 | 2 |
| json | node | warm-scaled | 4812000 | 0 | 0 | 0 | 6650 | 2 |
| json | node | warm-scaled | 4889100 | 0 | 0 | 0 | 7068 | 2 |
| json | node | warm-scaled | 4144700 | 0 | 0 | 0 | 6262 | 2 |
| json | node | warm-scaled | 3878500 | 0 | 0 | 0 | 5249 | 2 |
| json | node | warm-scaled | 4814100 | 0 | 0 | 0 | 6928 | 2 |
| json | node | warm-scaled | 4897600 | 0 | 0 | 0 | 7180 | 2 |
| json | node | warm-scaled | 3942200 | 0 | 0 | 0 | 6118 | 2 |
| json | node | warm-scaled | 3832900 | 0 | 0 | 0 | 5834 | 2 |
| json | node | warm-scaled | 4072500 | 0 | 0 | 0 | 6417 | 2 |
| promises | node | warm-scaled | 1768300 | 0 | 0 | 0 | 591 | 2 |
| promises | node | warm-scaled | 1390000 | 0 | 0 | 0 | 92 | 2 |
| promises | node | warm-scaled | 1243500 | 0 | 0 | 0 | 529 | 2 |
| promises | node | warm-scaled | 1032000 | 0 | 0 | 0 | 347 | 2 |
| promises | node | warm-scaled | 1337000 | 0 | 0 | 0 | 1011 | 2 |
| promises | node | warm-scaled | 1651500 | 0 | 0 | 0 | 775 | 2 |
| promises | node | warm-scaled | 1444100 | 0 | 0 | 0 | 278 | 2 |
| promises | node | warm-scaled | 1209800 | 0 | 0 | 0 | 391 | 2 |
| promises | node | warm-scaled | 1039000 | 0 | 0 | 0 | 492 | 2 |
| promises | node | warm-scaled | 1020200 | 0 | 0 | 0 | 388 | 2 |
| promises | node | warm-scaled | 1738500 | 0 | 0 | 0 | 719 | 2 |
| promises | node | warm-scaled | 1459300 | 0 | 0 | 0 | 184 | 2 |
| promises | node | warm-scaled | 1833500 | 0 | 0 | 0 | 1252 | 2 |
| promises | node | warm-scaled | 1101000 | 0 | 0 | 0 | 688 | 2 |
| promises | node | warm-scaled | 1199100 | 0 | 0 | 0 | 577 | 2 |
| promises | node | warm-scaled | 1907700 | 0 | 0 | 0 | 1243 | 2 |
| promises | node | warm-scaled | 1501700 | 0 | 0 | 0 | 333 | 2 |
| promises | node | warm-scaled | 1244200 | 0 | 0 | 0 | 447 | 2 |
| promises | node | warm-scaled | 1292100 | 0 | 0 | 0 | 944 | 2 |
| promises | node | warm-scaled | 998900 | 0 | 0 | 0 | 338 | 2 |
| promises | node | warm-scaled | 2045900 | 0 | 0 | 0 | 230 | 2 |
| promises | node | warm-scaled | 1525500 | 0 | 0 | 0 | 354 | 2 |
| promises | node | warm-scaled | 1293100 | 0 | 0 | 0 | 863 | 2 |
| promises | node | warm-scaled | 1002700 | 0 | 0 | 0 | 126 | 2 |
| promises | node | warm-scaled | 1252500 | 0 | 0 | 0 | 972 | 2 |
| fib | go | warm-scaled | 21245700 | 0 | 0 | 0 | 34494 | 0 |
| fib | go | warm-scaled | 21663400 | 0 | 0 | 0 | 36610 | 0 |
| fib | go | warm-scaled | 20408901 | 0 | 0 | 0 | 32457 | 0 |
| fib | go | warm-scaled | 21595101 | 0 | 0 | 0 | 35880 | 0 |
| fib | go | warm-scaled | 22768501 | 0 | 0 | 0 | 35291 | 0 |
| fib | go | warm-scaled | 21456300 | 0 | 0 | 0 | 34516 | 0 |
| fib | go | warm-scaled | 25254700 | 0 | 0 | 0 | 41333 | 0 |
| fib | go | warm-scaled | 21256500 | 0 | 0 | 0 | 35204 | 0 |
| fib | go | warm-scaled | 19615900 | 0 | 0 | 0 | 32950 | 0 |
| fib | go | warm-scaled | 20330301 | 0 | 0 | 0 | 33650 | 0 |
| fib | go | warm-scaled | 20021600 | 0 | 0 | 0 | 31631 | 0 |
| array | go | warm-scaled | 3728800 | 0 | 0 | 0 | -475 | 0 |
| array | go | warm-scaled | 3401300 | 0 | 0 | 0 | 128 | 0 |
| array | go | warm-scaled | 3621900 | 0 | 0 | 0 | 432 | 0 |
| array | go | warm-scaled | 3780700 | 0 | 0 | 0 | 494 | 0 |
| array | go | warm-scaled | 3585301 | 0 | 0 | 0 | -1100 | 0 |
| array | go | warm-scaled | 3632001 | 0 | 0 | 0 | 553 | 0 |
| array | go | warm-scaled | 4719301 | 0 | 0 | 0 | 1404 | 0 |
| array | go | warm-scaled | 3742300 | 0 | 0 | 0 | 663 | 0 |
| array | go | warm-scaled | 3760500 | 0 | 0 | 0 | 703 | 0 |
| array | go | warm-scaled | 4435201 | 0 | 0 | 0 | 745 | 0 |
| array | go | warm-scaled | 3809401 | 0 | 0 | 0 | 765 | 0 |
| array | go | warm-scaled | 3708300 | 0 | 0 | 0 | 692 | 0 |
| array | go | warm-scaled | 3981200 | 0 | 0 | 0 | -222 | 0 |
| array | go | warm-scaled | 3846200 | 0 | 0 | 0 | 1140 | 0 |
| array | go | warm-scaled | 3673500 | 0 | 0 | 0 | 49 | 0 |
| string | go | warm-scaled | 4364700 | 0 | 0 | 0 | 180 | 0 |
| string | go | warm-scaled | 4182100 | 0 | 0 | 0 | 1654 | 0 |
| string | go | warm-scaled | 4219200 | 0 | 0 | 0 | 1530 | 0 |
| string | go | warm-scaled | 4054500 | 0 | 0 | 0 | 1251 | 0 |
| string | go | warm-scaled | 4140600 | 0 | 0 | 0 | 157 | 0 |
| string | go | warm-scaled | 4289501 | 0 | 0 | 0 | 1817 | 0 |
| string | go | warm-scaled | 4169501 | 0 | 0 | 0 | 1203 | 0 |
| string | go | warm-scaled | 4254300 | 0 | 0 | 0 | 1737 | 0 |
| string | go | warm-scaled | 4377000 | 0 | 0 | 0 | 1829 | 0 |
| string | go | warm-scaled | 4247000 | 0 | 0 | 0 | 1543 | 0 |
| string | go | warm-scaled | 4283000 | 0 | 0 | 0 | 1678 | 0 |
| string | go | warm-scaled | 4337901 | 0 | 0 | 0 | 1789 | 0 |
| string | go | warm-scaled | 5084400 | 0 | 0 | 0 | 2968 | 0 |
| string | go | warm-scaled | 4526700 | 0 | 0 | 0 | 2098 | 0 |
| string | go | warm-scaled | 4301900 | 0 | 0 | 0 | 1662 | 0 |
| json | go | warm-scaled | 7848300 | 0 | 0 | 0 | 8026 | 0 |
| json | go | warm-scaled | 7929001 | 0 | 0 | 0 | 8781 | 0 |
| json | go | warm-scaled | 7741200 | 0 | 0 | 0 | 6438 | 0 |
| json | go | warm-scaled | 8184001 | 0 | 0 | 0 | 8969 | 0 |
| json | go | warm-scaled | 6942600 | 0 | 0 | 0 | 6004 | 0 |
| json | go | warm-scaled | 7767400 | 0 | 0 | 0 | 8652 | 0 |
| json | go | warm-scaled | 7807200 | 0 | 0 | 0 | 7201 | 0 |
| json | go | warm-scaled | 8699600 | 0 | 0 | 0 | 10421 | 0 |
| json | go | warm-scaled | 10169500 | 0 | 0 | 0 | 11517 | 0 |
| json | go | warm-scaled | 7086600 | 0 | 0 | 0 | 6968 | 0 |
| json | go | warm-scaled | 8272500 | 0 | 0 | 0 | 9906 | 0 |
| promises | go | warm-scaled | 5018200 | 0 | 0 | 0 | 895 | 0 |
| promises | go | warm-scaled | 3923900 | 0 | 0 | 0 | 873 | 0 |
| promises | go | warm-scaled | 6173700 | 0 | 0 | 0 | 4055 | 0 |
| promises | go | warm-scaled | 10376200 | 0 | 0 | 0 | 10179 | 0 |
| promises | go | warm-scaled | 5455200 | 0 | 0 | 0 | 663 | 0 |
| promises | go | warm-scaled | 3967200 | 0 | 0 | 0 | -2069 | 0 |
| promises | go | warm-scaled | 4184501 | 0 | 0 | 0 | 1993 | 0 |
| promises | go | warm-scaled | 3845600 | 0 | 0 | 0 | 1445 | 0 |
| promises | go | warm-scaled | 3906401 | 0 | 0 | 0 | 1239 | 0 |
| promises | go | warm-scaled | 4379100 | 0 | 0 | 0 | 1560 | 0 |
| promises | go | warm-scaled | 4876900 | 0 | 0 | 0 | 1928 | 0 |
| promises | go | warm-scaled | 4653900 | 0 | 0 | 0 | 1914 | 0 |
| promises | go | warm-scaled | 4176700 | 0 | 0 | 0 | 1065 | 0 |
| promises | go | warm-scaled | 6806500 | 0 | 0 | 0 | 6448 | 0 |
| promises | go | warm-scaled | 4342900 | 0 | 0 | 0 | 1604 | 0 |
| promises | go | warm-scaled | 4375800 | 0 | 0 | 0 | 857 | 0 |
| apis | go | hot | 580900 | 580900 | 580900 | 72000 | 0 | 0 |
| apis | go | hot | 405800 | 351600 | 477900 | 57640 | 0 | 0 |
| apis | go | hot | 460700 | 360200 | 705000 | 77142 | 0 | 0 |
| apis | go | hot | 885600 | 885600 | 885600 | 146000 | 0 | 0 |
| apis | go | hot | 564200 | 430500 | 802200 | 81360 | 0 | 0 |
| apis | go | hot | 513700 | 260100 | 714000 | 93437 | 0 | 0 |
| apis | go | hot | 446000 | 378100 | 602600 | 62642 | 0 | 0 |
| apis | go | hot | 432400 | 363100 | 604900 | 62040 | 0 | 0 |
| apis | go | hot | 504400 | 504400 | 504400 | 63000 | 0 | 0 |
| apis | go | hot | 417600 | 350300 | 529800 | 57630 | 0 | 0 |
| apis | go | hot | 431900 | 360700 | 554100 | 56848 | 0 | 0 |
| apis | go | hot | 560400 | 560400 | 560400 | 73000 | 0 | 0 |
| apis | go | hot | 406300 | 324900 | 507600 | 55020 | 0 | 0 |
| apis | go | hot | 427200 | 358600 | 606900 | 60957 | 0 | 0 |
| apis | go | hot | 619900 | 619900 | 619900 | 73000 | 0 | 0 |
| apis | go | hot | 432000 | 359400 | 525600 | 56420 | 0 | 0 |
| apis | go | hot | 416400 | 355400 | 507800 | 52514 | 0 | 0 |
| array_methods | go | hot | 878600 | 878600 | 878600 | 239000 | 0 | 0 |
| array_methods | go | hot | 526600 | 458600 | 645500 | 169730 | 0 | 0 |
| array_methods | go | hot | 558200 | 439200 | 836100 | 179700 | 0 | 0 |
| array_methods | go | hot | 631000 | 631000 | 631000 | 133000 | 0 | 0 |
| array_methods | go | hot | 630400 | 557600 | 781600 | 227360 | 0 | 0 |
| array_methods | go | hot | 601300 | 455500 | 916500 | 202022 | 0 | 0 |
| array_methods | go | hot | 754800 | 754800 | 754800 | 267000 | 0 | 0 |
| array_methods | go | hot | 527100 | 420300 | 701200 | 159770 | 0 | 0 |
| array_methods | go | hot | 502100 | 422900 | 629000 | 143836 | 0 | 0 |
| array_methods | go | hot | 690600 | 690600 | 690600 | 175000 | 0 | 0 |
| array_methods | go | hot | 531200 | 437200 | 640400 | 150970 | 0 | 0 |
| array_methods | go | hot | 510600 | 426500 | 673200 | 146319 | 0 | 0 |
| array_methods | go | hot | 668600 | 668600 | 668600 | 219000 | 0 | 0 |
| array_methods | go | hot | 515800 | 427200 | 669300 | 166570 | 0 | 0 |
| array_methods | go | hot | 549000 | 442900 | 812600 | 167553 | 0 | 0 |
| async | go | hot | 837600 | 837600 | 837600 | 420000 | 0 | 0 |
| async | go | hot | 782200 | 643500 | 1090100 | 430020 | 0 | 0 |
| async | go | hot | 741100 | 625700 | 999000 | 339202 | 0 | 0 |
| async | go | hot | 850400 | 850400 | 850400 | 404000 | 0 | 0 |
| async | go | hot | 774800 | 653100 | 1055100 | 399010 | 0 | 0 |
| async | go | hot | 749600 | 633800 | 1042900 | 339873 | 0 | 0 |
| async | go | hot | 932000 | 932000 | 932000 | 408000 | 0 | 0 |
| async | go | hot | 803900 | 656400 | 1169500 | 435190 | 0 | 0 |
| async | go | hot | 798400 | 649500 | 1233200 | 381317 | 0 | 0 |
| async | go | hot | 1085800 | 1085800 | 1085800 | 595000 | 0 | 0 |
| async | go | hot | 786500 | 624800 | 1007600 | 408340 | 0 | 0 |
| async | go | hot | 751100 | 640100 | 1028000 | 349154 | 0 | 0 |
| async | go | hot | 1227200 | 1227200 | 1227200 | 590000 | 0 | 0 |
| async | go | hot | 942700 | 685900 | 1485400 | 531890 | 0 | 0 |
| async | go | hot | 843100 | 666700 | 1287300 | 429777 | 0 | 0 |
| for_of | go | hot | 882700 | 882700 | 882700 | 244000 | 0 | 0 |
| for_of | go | hot | 838300 | 699400 | 1209800 | 327760 | 0 | 0 |
| for_of | go | hot | 550400 | 439200 | 823500 | 179969 | 0 | 0 |
| for_of | go | hot | 529200 | 431800 | 711100 | 159091 | 0 | 0 |
| for_of | go | hot | 867500 | 867500 | 867500 | 339000 | 0 | 0 |
| for_of | go | hot | 681700 | 582700 | 890700 | 248240 | 0 | 0 |
| for_of | go | hot | 540200 | 439600 | 737900 | 166637 | 0 | 0 |
| for_of | go | hot | 537600 | 433000 | 815000 | 171404 | 0 | 0 |
| for_of | go | hot | 4619600 | 4619600 | 4619600 | 183000 | 0 | 0 |
| for_of | go | hot | 590500 | 478800 | 810000 | 234819 | 0 | 0 |
| for_of | go | hot | 503000 | 425000 | 667600 | 148189 | 0 | 0 |
| for_of | go | hot | 497800 | 417800 | 652500 | 143287 | 0 | 0 |
| for_of | go | hot | 916400 | 916400 | 916400 | 352000 | 0 | 0 |
| for_of | go | hot | 573900 | 453300 | 757500 | 195910 | 0 | 0 |
| for_of | go | hot | 549900 | 437100 | 816400 | 173085 | 0 | 0 |
| for_of | go | hot | 729300 | 729300 | 729300 | 185000 | 0 | 0 |
| for_of | go | hot | 583100 | 454000 | 747800 | 195890 | 0 | 0 |
| for_of | go | hot | 515600 | 425600 | 692300 | 151643 | 0 | 0 |
| generics | go | hot | 553900 | 553900 | 553900 | 91000 | 0 | 0 |
| generics | go | hot | 464900 | 380400 | 628100 | 49190 | 0 | 0 |
| generics | go | hot | 397400 | 332300 | 518500 | 34108 | 0 | 0 |
| generics | go | hot | 405600 | 336200 | 565900 | 33189 | 0 | 0 |
| generics | go | hot | 454900 | 454900 | 454900 | 92000 | 0 | 0 |
| generics | go | hot | 362600 | 307200 | 414400 | 28070 | 0 | 0 |
| generics | go | hot | 386100 | 328600 | 473200 | 27269 | 0 | 0 |
| generics | go | hot | 420400 | 420400 | 420400 | 30000 | 0 | 0 |
| generics | go | hot | 380300 | 303900 | 450000 | 30880 | 0 | 0 |
| generics | go | hot | 392600 | 331100 | 476500 | 28105 | 0 | 0 |
| generics | go | hot | 676800 | 676800 | 676800 | 56000 | 0 | 0 |
| generics | go | hot | 374800 | 313200 | 456200 | 27960 | 0 | 0 |
| generics | go | hot | 413500 | 338400 | 577700 | 35434 | 0 | 0 |
| generics | go | hot | 423600 | 423600 | 423600 | 47000 | 0 | 0 |
| generics | go | hot | 366500 | 301800 | 429500 | 31360 | 0 | 0 |
| generics | go | hot | 388700 | 330300 | 473000 | 28766 | 0 | 0 |
| microtasks | go | hot | 359800 | 359800 | 359800 | 16000 | 0 | 0 |
| microtasks | go | hot | 374100 | 309700 | 461500 | 18230 | 0 | 0 |
| microtasks | go | hot | 377600 | 319300 | 453700 | 18257 | 0 | 0 |
| microtasks | go | hot | 435500 | 435500 | 435500 | 23000 | 0 | 0 |
| microtasks | go | hot | 375300 | 306800 | 452100 | 17280 | 0 | 0 |
| microtasks | go | hot | 404700 | 331600 | 554500 | 22078 | 0 | 0 |
| microtasks | go | hot | 470600 | 470600 | 470600 | 22000 | 0 | 0 |
| microtasks | go | hot | 368500 | 305000 | 469000 | 18710 | 0 | 0 |
| microtasks | go | hot | 378500 | 321500 | 444300 | 17692 | 0 | 0 |
| microtasks | go | hot | 553100 | 553100 | 553100 | 29000 | 0 | 0 |
| microtasks | go | hot | 355600 | 294200 | 453700 | 29270 | 0 | 0 |
| microtasks | go | hot | 384800 | 324800 | 468800 | 18979 | 0 | 0 |
| microtasks | go | hot | 518100 | 518100 | 518100 | 27000 | 0 | 0 |
| microtasks | go | hot | 482000 | 340200 | 625100 | 30310 | 0 | 0 |
| microtasks | go | hot | 394900 | 328900 | 545700 | 24228 | 0 | 0 |
| microtasks | go | hot | 380500 | 322500 | 459800 | 18303 | 0 | 0 |
| modules | go | hot | 475200 | 475200 | 475200 | 10000 | 0 | 0 |
| modules | go | hot | 350700 | 302900 | 417700 | 9900 | 0 | 0 |
| modules | go | hot | 373800 | 316100 | 454500 | 10495 | 0 | 0 |
| modules | go | hot | 899100 | 899100 | 899100 | 23000 | 0 | 0 |
| modules | go | hot | 356300 | 301200 | 416600 | 9380 | 0 | 0 |
| modules | go | hot | 384400 | 320400 | 526200 | 11916 | 0 | 0 |
| modules | go | hot | 612200 | 612200 | 612200 | 18000 | 0 | 0 |
| modules | go | hot | 357800 | 285300 | 468000 | 10580 | 0 | 0 |
| modules | go | hot | 378600 | 320700 | 467400 | 11018 | 0 | 0 |
| modules | go | hot | 420100 | 420100 | 420100 | 12000 | 0 | 0 |
| modules | go | hot | 368900 | 310500 | 425300 | 9720 | 0 | 0 |
| modules | go | hot | 382800 | 318100 | 502000 | 12281 | 0 | 0 |
| modules | go | hot | 617000 | 617000 | 617000 | 27000 | 0 | 0 |
| modules | go | hot | 598600 | 379900 | 1143300 | 23539 | 0 | 0 |
| modules | go | hot | 451800 | 380200 | 563700 | 13628 | 0 | 0 |
| modules | go | hot | 394200 | 324000 | 511000 | 11426 | 0 | 0 |
| ops | go | hot | 566900 | 566900 | 566900 | 85000 | 0 | 0 |
| ops | go | hot | 424600 | 353800 | 513700 | 79220 | 0 | 0 |
| ops | go | hot | 442800 | 371500 | 596700 | 81240 | 0 | 0 |
| ops | go | hot | 948400 | 948400 | 948400 | 126000 | 0 | 0 |
| ops | go | hot | 572900 | 334300 | 935300 | 121110 | 0 | 0 |
| ops | go | hot | 551700 | 270100 | 890000 | 120740 | 0 | 0 |
| ops | go | hot | 620000 | 620000 | 620000 | 172000 | 0 | 0 |
| ops | go | hot | 604900 | 458700 | 858800 | 112739 | 0 | 0 |
| ops | go | hot | 543200 | 275800 | 897600 | 192092 | 0 | 0 |
| ops | go | hot | 473900 | 397600 | 620800 | 86930 | 0 | 0 |
| ops | go | hot | 458700 | 381600 | 644400 | 89905 | 0 | 0 |
| ops | go | hot | 832400 | 832400 | 832400 | 161000 | 0 | 0 |
| ops | go | hot | 444500 | 365900 | 557800 | 87480 | 0 | 0 |
| ops | go | hot | 445900 | 376700 | 567500 | 79875 | 0 | 0 |
| ops | go | hot | 681300 | 681300 | 681300 | 154000 | 0 | 0 |
| ops | go | hot | 517500 | 433800 | 665600 | 103570 | 0 | 0 |
| ops | go | hot | 444400 | 373900 | 559000 | 78720 | 0 | 0 |
| ops | go | hot | 450800 | 377600 | 636200 | 87892 | 0 | 0 |
| promises | go | hot | 527200 | 527200 | 527200 | 39000 | 0 | 0 |
| promises | go | hot | 417500 | 332800 | 497100 | 33760 | 0 | 0 |
| promises | go | hot | 386200 | 327900 | 468500 | 28876 | 0 | 0 |
| promises | go | hot | 446800 | 446800 | 446800 | 60000 | 0 | 0 |
| promises | go | hot | 374100 | 327100 | 471300 | 29420 | 0 | 0 |
| promises | go | hot | 401800 | 334500 | 517100 | 31423 | 0 | 0 |
| promises | go | hot | 648400 | 648400 | 648400 | 38000 | 0 | 0 |
| promises | go | hot | 407200 | 333200 | 477200 | 32250 | 0 | 0 |
| promises | go | hot | 407200 | 337300 | 565200 | 35661 | 0 | 0 |
| promises | go | hot | 457500 | 457500 | 457500 | 32000 | 0 | 0 |
| promises | go | hot | 378300 | 321100 | 515000 | 32570 | 0 | 0 |
| promises | go | hot | 385700 | 328700 | 463900 | 28460 | 0 | 0 |
| promises | go | hot | 451400 | 451400 | 451400 | 46000 | 0 | 0 |
| promises | go | hot | 384100 | 333800 | 468100 | 30520 | 0 | 0 |
| promises | go | hot | 387700 | 327000 | 475900 | 28383 | 0 | 0 |
| string_methods | go | hot | 772900 | 772900 | 772900 | 274000 | 0 | 0 |
| string_methods | go | hot | 490300 | 413800 | 622700 | 140800 | 0 | 0 |
| string_methods | go | hot | 498700 | 414000 | 738000 | 137638 | 0 | 0 |
| string_methods | go | hot | 505600 | 505600 | 505600 | 137000 | 0 | 0 |
| string_methods | go | hot | 502800 | 413400 | 650600 | 137110 | 0 | 0 |
| string_methods | go | hot | 484700 | 409500 | 645400 | 126618 | 0 | 0 |
| string_methods | go | hot | 562900 | 562900 | 562900 | 162000 | 0 | 0 |
| string_methods | go | hot | 485300 | 420800 | 625300 | 130700 | 0 | 0 |
| string_methods | go | hot | 480600 | 409400 | 636700 | 124555 | 0 | 0 |
| string_methods | go | hot | 580000 | 580000 | 580000 | 225000 | 0 | 0 |
| string_methods | go | hot | 486600 | 414500 | 617500 | 130090 | 0 | 0 |
| string_methods | go | hot | 505000 | 414000 | 728900 | 139532 | 0 | 0 |
| string_methods | go | hot | 589700 | 589700 | 589700 | 152000 | 0 | 0 |
| string_methods | go | hot | 577000 | 478300 | 831100 | 188180 | 0 | 0 |
| string_methods | go | hot | 476800 | 408900 | 601300 | 117766 | 0 | 0 |
| string_methods | go | hot | 476000 | 410400 | 610800 | 118654 | 0 | 0 |
| switch | go | hot | 505600 | 505600 | 505600 | 33000 | 0 | 0 |
| switch | go | hot | 387200 | 321300 | 520400 | 19600 | 0 | 0 |
| switch | go | hot | 415200 | 335501 | 578100 | 22385 | 0 | 0 |
| switch | go | hot | 524200 | 524200 | 524200 | 98000 | 0 | 0 |
| switch | go | hot | 461800 | 395900 | 594900 | 29460 | 0 | 0 |
| switch | go | hot | 384000 | 326200 | 461300 | 18775 | 0 | 0 |
| switch | go | hot | 381900 | 321600 | 462100 | 18412 | 0 | 0 |
| switch | go | hot | 583200 | 583200 | 583200 | 41000 | 0 | 0 |
| switch | go | hot | 378100 | 291600 | 577000 | 41650 | 0 | 0 |
| switch | go | hot | 453800 | 368100 | 654100 | 26205 | 0 | 0 |
| switch | go | hot | 586000 | 586000 | 586000 | 21000 | 0 | 0 |
| switch | go | hot | 463900 | 394100 | 634300 | 22720 | 0 | 0 |
| switch | go | hot | 406800 | 193700 | 569400 | 36322 | 0 | 0 |
| switch | go | hot | 697800 | 697800 | 697800 | 52000 | 0 | 0 |
| switch | go | hot | 379500 | 313500 | 434300 | 21750 | 0 | 0 |
| switch | go | hot | 385000 | 326800 | 469500 | 18242 | 0 | 0 |
| throws | go | hot | 695200 | 695200 | 695200 | 126000 | 0 | 0 |
| throws | go | hot | 552800 | 438400 | 829100 | 63640 | 0 | 0 |
| throws | go | hot | 432300 | 351300 | 594400 | 37036 | 0 | 0 |
| throws | go | hot | 389400 | 328500 | 472800 | 28475 | 0 | 0 |
| throws | go | hot | 572200 | 572200 | 572200 | 28000 | 0 | 0 |
| throws | go | hot | 365600 | 308200 | 539400 | 32960 | 0 | 0 |
| throws | go | hot | 389600 | 330900 | 471800 | 28793 | 0 | 0 |
| throws | go | hot | 553300 | 553300 | 553300 | 111000 | 0 | 0 |
| throws | go | hot | 385200 | 313200 | 455900 | 28340 | 0 | 0 |
| throws | go | hot | 435300 | 354000 | 601500 | 40509 | 0 | 0 |
| throws | go | hot | 652200 | 652200 | 652200 | 37000 | 0 | 0 |
| throws | go | hot | 456500 | 397700 | 595800 | 36430 | 0 | 0 |
| throws | go | hot | 401300 | 339000 | 494400 | 31001 | 0 | 0 |
| throws | go | hot | 392000 | 330300 | 479100 | 29460 | 0 | 0 |
| throws | go | hot | 517800 | 517800 | 517800 | 85000 | 0 | 0 |
| throws | go | hot | 390000 | 325700 | 480600 | 31740 | 0 | 0 |
| throws | go | hot | 408000 | 338400 | 588200 | 36962 | 0 | 0 |
| try_catch | go | hot | 564900 | 564900 | 564900 | 172000 | 0 | 0 |
| try_catch | go | hot | 509100 | 418800 | 678800 | 169380 | 0 | 0 |
| try_catch | go | hot | 562000 | 445300 | 779500 | 167223 | 0 | 0 |
| try_catch | go | hot | 920900 | 920900 | 920900 | 322000 | 0 | 0 |
| try_catch | go | hot | 662100 | 516900 | 869900 | 208750 | 0 | 0 |
| try_catch | go | hot | 517400 | 435100 | 679400 | 142764 | 0 | 0 |
| try_catch | go | hot | 540900 | 439900 | 784600 | 160108 | 0 | 0 |
| try_catch | go | hot | 837500 | 837500 | 837500 | 206000 | 0 | 0 |
| try_catch | go | hot | 514900 | 419900 | 617300 | 148240 | 0 | 0 |
| try_catch | go | hot | 500700 | 428600 | 619500 | 132697 | 0 | 0 |
| try_catch | go | hot | 660200 | 660200 | 660200 | 175000 | 0 | 0 |
| try_catch | go | hot | 517400 | 445100 | 661000 | 152120 | 0 | 0 |
| try_catch | go | hot | 570200 | 451800 | 883300 | 180901 | 0 | 0 |
| try_catch | go | hot | 616300 | 616300 | 616300 | 140000 | 0 | 0 |
| try_catch | go | hot | 520800 | 429100 | 631100 | 158510 | 0 | 0 |
| try_catch | go | hot | 514400 | 433300 | 677700 | 146418 | 0 | 0 |
| type_erasure | go | hot | 460500 | 460500 | 460500 | 75000 | 0 | 0 |
| type_erasure | go | hot | 421400 | 367300 | 501700 | 55940 | 0 | 0 |
| type_erasure | go | hot | 408200 | 352400 | 493100 | 47612 | 0 | 0 |
| type_erasure | go | hot | 509100 | 509100 | 509100 | 69000 | 0 | 0 |
| type_erasure | go | hot | 474900 | 379000 | 576600 | 60220 | 0 | 0 |
| type_erasure | go | hot | 431200 | 360500 | 617100 | 57864 | 0 | 0 |
| type_erasure | go | hot | 492500 | 492500 | 492500 | 64000 | 0 | 0 |
| type_erasure | go | hot | 399900 | 330100 | 501200 | 58660 | 0 | 0 |
| type_erasure | go | hot | 404000 | 343600 | 491500 | 47616 | 0 | 0 |
| type_erasure | go | hot | 672300 | 672300 | 672300 | 127000 | 0 | 0 |
| type_erasure | go | hot | 400500 | 337600 | 463000 | 50750 | 0 | 0 |
| type_erasure | go | hot | 417200 | 353300 | 559100 | 54940 | 0 | 0 |
| type_erasure | go | hot | 677100 | 677100 | 677100 | 102000 | 0 | 0 |
| type_erasure | go | hot | 392700 | 316800 | 452000 | 49830 | 0 | 0 |
| type_erasure | go | hot | 424600 | 357200 | 604900 | 57819 | 0 | 0 |
| utilities | go | hot | 642500 | 642500 | 642500 | 106000 | 0 | 0 |
| utilities | go | hot | 417200 | 342300 | 562000 | 65320 | 0 | 0 |
| utilities | go | hot | 421100 | 360800 | 523600 | 60578 | 0 | 0 |
| utilities | go | hot | 554500 | 554500 | 554500 | 123000 | 0 | 0 |
| utilities | go | hot | 404600 | 339500 | 515600 | 63560 | 0 | 0 |
| utilities | go | hot | 417400 | 356600 | 517000 | 60105 | 0 | 0 |
| utilities | go | hot | 463900 | 463900 | 463900 | 47000 | 0 | 0 |
| utilities | go | hot | 434400 | 357000 | 543300 | 70150 | 0 | 0 |
| utilities | go | hot | 448900 | 373200 | 682400 | 78851 | 0 | 0 |
| utilities | go | hot | 473800 | 473800 | 473800 | 83000 | 0 | 0 |
| utilities | go | hot | 427900 | 357800 | 490800 | 61660 | 0 | 0 |
| utilities | go | hot | 424100 | 359500 | 531400 | 62139 | 0 | 0 |
| utilities | go | hot | 474400 | 474400 | 474400 | 102000 | 0 | 0 |
| utilities | go | hot | 413500 | 356900 | 497200 | 68390 | 0 | 0 |
| utilities | go | hot | 429100 | 360400 | 588500 | 72466 | 0 | 0 |
| fib | go | hot-scaled | 22659300 | 0 | 0 | 0 | 43415 | 0 |
| fib | go | hot-scaled | 17809400 | 0 | 0 | 0 | 34742 | 0 |
| fib | go | hot-scaled | 17219700 | 0 | 0 | 0 | 33619 | 0 |
| fib | go | hot-scaled | 17479500 | 0 | 0 | 0 | 33472 | 0 |
| fib | go | hot-scaled | 17256500 | 0 | 0 | 0 | 33536 | 0 |
| fib | go | hot-scaled | 17483000 | 0 | 0 | 0 | 34122 | 0 |
| fib | go | hot-scaled | 22448500 | 0 | 0 | 0 | 43410 | 0 |
| fib | go | hot-scaled | 17955900 | 0 | 0 | 0 | 34856 | 0 |
| fib | go | hot-scaled | 17395301 | 0 | 0 | 0 | 34018 | 0 |
| fib | go | hot-scaled | 19364700 | 0 | 0 | 0 | 37425 | 0 |
| fib | go | hot-scaled | 24192600 | 0 | 0 | 0 | 47545 | 0 |
| fib | go | hot-scaled | 17382300 | 0 | 0 | 0 | 33997 | 0 |
| fib | go | hot-scaled | 17425900 | 0 | 0 | 0 | 33970 | 0 |
| fib | go | hot-scaled | 17323800 | 0 | 0 | 0 | 33353 | 0 |
| fib | go | hot-scaled | 17633900 | 0 | 0 | 0 | 34321 | 0 |
| fib | go | hot-scaled | 18017700 | 0 | 0 | 0 | 35260 | 0 |
| array | go | hot-scaled | 876300 | 0 | 0 | 0 | 644 | 0 |
| array | go | hot-scaled | 670900 | 0 | 0 | 0 | 532 | 0 |
| array | go | hot-scaled | 711600 | 0 | 0 | 0 | 678 | 0 |
| array | go | hot-scaled | 936600 | 0 | 0 | 0 | 625 | 0 |
| array | go | hot-scaled | 686200 | 0 | 0 | 0 | 595 | 0 |
| array | go | hot-scaled | 657300 | 0 | 0 | 0 | 573 | 0 |
| array | go | hot-scaled | 768500 | 0 | 0 | 0 | 768 | 0 |
| array | go | hot-scaled | 646600 | 0 | 0 | 0 | 529 | 0 |
| array | go | hot-scaled | 640900 | 0 | 0 | 0 | 542 | 0 |
| array | go | hot-scaled | 787200 | 0 | 0 | 0 | 599 | 0 |
| array | go | hot-scaled | 652200 | 0 | 0 | 0 | 561 | 0 |
| array | go | hot-scaled | 646300 | 0 | 0 | 0 | 399 | 0 |
| array | go | hot-scaled | 655300 | 0 | 0 | 0 | 403 | 0 |
| array | go | hot-scaled | 678500 | 0 | 0 | 0 | 550 | 0 |
| array | go | hot-scaled | 654000 | 0 | 0 | 0 | 561 | 0 |
| string | go | hot-scaled | 1087300 | 0 | 0 | 0 | 1085 | 0 |
| string | go | hot-scaled | 1143800 | 0 | 0 | 0 | 1362 | 0 |
| string | go | hot-scaled | 1482900 | 0 | 0 | 0 | 2194 | 0 |
| string | go | hot-scaled | 1571400 | 0 | 0 | 0 | 1870 | 0 |
| string | go | hot-scaled | 1107300 | 0 | 0 | 0 | 1297 | 0 |
| string | go | hot-scaled | 1069800 | 0 | 0 | 0 | 1358 | 0 |
| string | go | hot-scaled | 1264900 | 0 | 0 | 0 | 1502 | 0 |
| string | go | hot-scaled | 996400 | 0 | 0 | 0 | 1249 | 0 |
| string | go | hot-scaled | 988200 | 0 | 0 | 0 | 1177 | 0 |
| string | go | hot-scaled | 1325700 | 0 | 0 | 0 | 1408 | 0 |
| string | go | hot-scaled | 1034900 | 0 | 0 | 0 | 1357 | 0 |
| string | go | hot-scaled | 1047000 | 0 | 0 | 0 | 1330 | 0 |
| string | go | hot-scaled | 1290400 | 0 | 0 | 0 | 1284 | 0 |
| string | go | hot-scaled | 985100 | 0 | 0 | 0 | 1253 | 0 |
| string | go | hot-scaled | 980000 | 0 | 0 | 0 | 1213 | 0 |
| json | go | hot-scaled | 5399700 | 0 | 0 | 0 | 9622 | 0 |
| json | go | hot-scaled | 3053300 | 0 | 0 | 0 | 5305 | 0 |
| json | go | hot-scaled | 3119400 | 0 | 0 | 0 | 5471 | 0 |
| json | go | hot-scaled | 9024700 | 0 | 0 | 0 | 16453 | 0 |
| json | go | hot-scaled | 3778100 | 0 | 0 | 0 | 6498 | 0 |
| json | go | hot-scaled | 3511800 | 0 | 0 | 0 | 6021 | 0 |
| json | go | hot-scaled | 5680900 | 0 | 0 | 0 | 10024 | 0 |
| json | go | hot-scaled | 3503900 | 0 | 0 | 0 | 6182 | 0 |
| json | go | hot-scaled | 3201601 | 0 | 0 | 0 | 5608 | 0 |
| json | go | hot-scaled | 5700500 | 0 | 0 | 0 | 10349 | 0 |
| json | go | hot-scaled | 3156700 | 0 | 0 | 0 | 5530 | 0 |
| json | go | hot-scaled | 3405200 | 0 | 0 | 0 | 6010 | 0 |
| json | go | hot-scaled | 8878000 | 0 | 0 | 0 | 16067 | 0 |
| json | go | hot-scaled | 3651401 | 0 | 0 | 0 | 6377 | 0 |
| json | go | hot-scaled | 5397600 | 0 | 0 | 0 | 9861 | 0 |
| promises | go | hot-scaled | 1258100 | 0 | 0 | 0 | 1465 | 0 |
| promises | go | hot-scaled | 868800 | 0 | 0 | 0 | 812 | 0 |
| promises | go | hot-scaled | 970000 | 0 | 0 | 0 | 1076 | 0 |
| promises | go | hot-scaled | 1212400 | 0 | 0 | 0 | 926 | 0 |
| promises | go | hot-scaled | 842600 | 0 | 0 | 0 | 816 | 0 |
| promises | go | hot-scaled | 783600 | 0 | 0 | 0 | 752 | 0 |
| promises | go | hot-scaled | 1510400 | 0 | 0 | 0 | 1992 | 0 |
| promises | go | hot-scaled | 782700 | 0 | 0 | 0 | 707 | 0 |
| promises | go | hot-scaled | 824900 | 0 | 0 | 0 | 782 | 0 |
| promises | go | hot-scaled | 1132000 | 0 | 0 | 0 | 1207 | 0 |
| promises | go | hot-scaled | 1005500 | 0 | 0 | 0 | 1208 | 0 |
| promises | go | hot-scaled | 799000 | 0 | 0 | 0 | 577 | 0 |
| promises | go | hot-scaled | 1567000 | 0 | 0 | 0 | 2045 | 0 |
| promises | go | hot-scaled | 865700 | 0 | 0 | 0 | 712 | 0 |
| promises | go | hot-scaled | 811100 | 0 | 0 | 0 | 809 | 0 |
| promises | go | hot-scaled | 825000 | 0 | 0 | 0 | 807 | 0 |
