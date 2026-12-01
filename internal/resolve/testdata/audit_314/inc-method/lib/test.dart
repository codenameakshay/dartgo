class C { void m() {} void f() { m++; } }
extension E on int { void m() {} }
void f() { E(1).m++; }
