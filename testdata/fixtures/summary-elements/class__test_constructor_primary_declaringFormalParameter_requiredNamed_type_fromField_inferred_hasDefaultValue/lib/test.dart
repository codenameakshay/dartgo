class A {
  num get foo => 0;
}

class B({final foo = 0}) implements A {}
