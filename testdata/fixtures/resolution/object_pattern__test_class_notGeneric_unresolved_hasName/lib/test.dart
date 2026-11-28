abstract class A {}

void f(x) {
  switch (x) {
    case A(foo: 0):
      break;
  }
}
