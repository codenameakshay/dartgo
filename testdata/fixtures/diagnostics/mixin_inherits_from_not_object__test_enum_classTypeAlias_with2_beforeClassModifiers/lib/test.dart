// %before-language-feature: class-modifiers
class A {}
class B {}
class C = Object with A, B;
enum E with C {
  v
}
