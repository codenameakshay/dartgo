abstract class Animal {
  String get name;
  int legs() => 4;
  String describe() => '$name has ${legs()} legs';
}

class Dog extends Animal {
  @override
  String get name => 'dog';
}

class Bird extends Animal {
  @override
  String get name => 'bird';
  @override
  int legs() => 2;
}

String all(List<Animal> as) {
  var out = '';
  for (var a in as) {
    out += a.describe();
  }
  return out;
}
