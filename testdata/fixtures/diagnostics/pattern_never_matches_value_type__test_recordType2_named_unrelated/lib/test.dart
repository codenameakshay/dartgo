void f(({A f1,}) x) {
  if (x case ({R f1,}) _) {}
}

final class A {}
class R {}
