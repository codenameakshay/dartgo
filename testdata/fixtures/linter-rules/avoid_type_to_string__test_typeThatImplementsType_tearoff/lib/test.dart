class Type2 implements Type {}
void f(Type2 t) {
  foo(t.toString);
}
void foo(String Function() p) {}
