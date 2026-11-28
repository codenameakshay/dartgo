final class A {}
sealed class AA extends A {}
mixin B {}
class C = Object with B implements AA;
