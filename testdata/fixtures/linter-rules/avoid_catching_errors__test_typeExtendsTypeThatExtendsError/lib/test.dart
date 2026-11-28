void f() {
  try {} on D {}
}

class D extends C {}
class C extends Error {}
