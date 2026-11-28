abstract class A {}

void f(x) {
  switch (x) {
    case A(: var foo):
      break;
  }
}
