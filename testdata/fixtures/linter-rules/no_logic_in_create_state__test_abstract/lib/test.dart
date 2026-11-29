import 'package:flutter/widgets.dart';

abstract class MyWidget extends StatefulWidget {
  @override
  MyState createState();
}

abstract class MyState extends State<MyWidget> {
  int field = 0;
}
