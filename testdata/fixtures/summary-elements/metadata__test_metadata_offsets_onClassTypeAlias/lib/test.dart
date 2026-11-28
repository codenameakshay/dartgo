const foo = 0;

class A {}

mixin M {}

@foo
class B<@foo T> = A with M;
