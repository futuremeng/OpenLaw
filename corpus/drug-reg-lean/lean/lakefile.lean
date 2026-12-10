import Lake
open Lake DSL

package «drugRegLean» where
  leanOptions := #[⟨`autoImplicit, false⟩]

@[default_target]
lean_lib «DrugReg» where
  srcDir := "."
