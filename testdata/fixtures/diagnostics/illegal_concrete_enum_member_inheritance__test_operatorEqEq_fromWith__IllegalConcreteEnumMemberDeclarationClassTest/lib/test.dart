mixin M {
  bool operator ==(Object other) => false;
}

abstract class B with M implements Enum {}
