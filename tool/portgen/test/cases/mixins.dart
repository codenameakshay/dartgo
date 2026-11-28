mixin Named {
  String name = 'x';
  String greet() => 'hi $name';
}

mixin Counter {
  int count = 0;
  void inc() {
    count++;
  }
}

class Base {
  int id = 1;
  String describe() => 'base $id';
}

class Thing extends Base with Named, Counter {
  @override
  String describe() => '${super.describe()} ${greet()}';
}

int run() {
  var t = Thing();
  t.inc();
  t.name = 'y';
  return t.count + t.id;
}
