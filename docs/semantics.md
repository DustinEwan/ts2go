# Semantic mapping

All dynamic values are represented by `tsgo.Value`. Native Go scalars are used only inside the runtime.

| JavaScript concept | Representation |
| --- | --- |
| `undefined` | `tsgo.Undefined` singleton |
| `null` | `tsgo.Null` singleton |
| `number` | IEEE-754 `float64` inside `tsgo.Value` |
| `string` | UTF-16 code units inside `tsgo.String` |
| object | ordered property map (`tsgo.Object`) |
| array | sparse ordered storage with hole tracking (`tsgo.Array`) |
| `any` / `unknown` | tagged `tsgo.Value` |
| function | `tsgo.Function` wrapping a Go closure |
| thrown value | runtime panic payload, recovered at the program boundary |
| `+`, `==`, truthiness, `typeof` | explicit runtime operations |
| JSON | custom encoder/decoder for JS-compatible ordering and `undefined` handling |

Runtime tracing or profiling may guide future specialization, but it cannot establish correctness. Specializations require guards and a fallback to JS semantics.
