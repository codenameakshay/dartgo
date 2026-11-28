enum Planet {
  mercury(3.3, 2.4),
  earth(5.9, 6.3);

  final double mass;
  final double radius;
  const Planet(this.mass, this.radius);

  double get density => mass / radius;
  String label() => '$name:$index';
  static Planet heaviest() => earth;
}

double d(Planet p) => p.density + p.mass;
