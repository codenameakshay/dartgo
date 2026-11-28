class S {
  int get foo => 0;
}

mixin M {
  int foo() => 0;
}

class C = S with M;
