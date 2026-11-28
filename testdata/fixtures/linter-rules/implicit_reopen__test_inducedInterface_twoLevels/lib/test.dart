interface class I {}
sealed class S extends I {}
sealed class S2 extends S {}
class C extends S2 {}
