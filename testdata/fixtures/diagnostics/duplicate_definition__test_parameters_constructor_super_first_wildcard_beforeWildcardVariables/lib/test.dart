// %before-language-feature: wildcard-variables

class A {
  int? _;
  A(this._);
}
class B extends A {
  B(super._, super._);
}
