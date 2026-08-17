class Artist {
  final String mbid;
  final String name;

  Artist({
    required this.mbid,
    required this.name,
  });

  factory Artist.fromJson(Map<String, dynamic> json) {
    return Artist(
      mbid: json['mbid'],
      name: json['name'],
    );
  }
}

class Song {
  final String mbid;
  final String name;
  final Artist artist;

  Song({
    required this.mbid,
    required this.name,
    required this.artist,
  });

  factory Song.fromJson(Map<String, dynamic> json) {
    return Song(
      mbid: json['mbid'],
      name: json['name'],
      artist: Artist.fromJson(json['artist']),
    );
  }
}
