// %before-language-feature: class-modifiers
class A {}
class B {}
class C = Object with A, B;
class D extends Object with C {}
