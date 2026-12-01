class A { static A a() => A(); }
class B extends A { bool f() => super == .a(); }
