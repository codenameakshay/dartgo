final class A {}
sealed class AA extends A {}
mixin B {}
interface class C = Object with B implements AA;
