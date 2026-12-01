class C { void m() {} static int x=0; }
typedef F = void Function();
void f(C c, dynamic d) { --c.m; C?.x = 1; F.x = 2; d.new = 3; }
