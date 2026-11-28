sealed class Shape {}

class Circle extends Shape {
  final double radius;
  Circle(this.radius);
}

class Rect extends Shape {
  final double w;
  final double h;
  Rect(this.w, this.h);
}

class Empty extends Shape {}

double area(Shape s) {
  switch (s) {
    case Circle(:var radius):
      return 3.14 * radius * radius;
    case Rect(w: var w, h: var h):
      return w * h;
    case Empty():
      return 0;
  }
}

String kind(Shape s) {
  switch (s) {
    case Circle c when c.radius > 10:
      return 'big circle';
    case Circle():
      return 'circle';
    default:
      return 'other';
  }
}

int code(int n) {
  switch (n) {
    case 1:
    case 2:
      return 10;
    case 3:
      return 30;
    default:
      return 0;
  }
}
