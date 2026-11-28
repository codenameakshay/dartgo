sealed class A {}

class B extends A {}

mixin M on A {}

void f(A x) {
  switch (x) {
    case B _:
      break;
  }
}
