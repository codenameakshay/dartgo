void f(Object? x) {
  switch (x) {
    case const A():
      break;
  }
}

class A {
  const A();
}
