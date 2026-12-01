// %before-language-feature: class-modifiers
class A {}
class B extends Object with A {}
enum E with B {
  v
}
