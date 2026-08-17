import 'package:flutter/material.dart';
import '../api.dart';
import '../models/song.dart';

class PlaylistPage extends StatefulWidget {
  final int userId;

  const PlaylistPage({
    super.key,
    required this.userId,
  });

  @override
  State<PlaylistPage> createState() => _PlaylistPageState();
}

class _PlaylistPageState extends State<PlaylistPage> {
  final int limit = 20;

  int currentPage = 0;
  List<Song> songs = [];
  bool loading = false;
  bool hasNextPage = false;

  @override
  void initState() {
    super.initState();
    loadPlaylist();
  }

  Future<void> loadPlaylist() async {
    setState(() {
      loading = true;
    });

    try {
      final result = await playlistQuery(
        widget.userId,
        limit,
        currentPage,
      );

      if (!mounted) return;

      setState(() {
        songs = result;
        hasNextPage = result.length == limit;
      });
    } catch (e) {
      if (!mounted) return;

      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(e.toString()),
        ),
      );
    } finally {
      if (mounted) {
        setState(() {
          loading = false;
        });
      }
    }
  }

  Future<void> handleDelete(Song song) async {
    try {
      await playlistDelete(widget.userId, song.mbid);

      await loadPlaylist();
    } catch (e) {
      if (!mounted) return;

      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(e.toString()),
        ),
      );
    }
  }

  void nextPage() {
    if (!hasNextPage) return;

    setState(() {
      currentPage++;
    });

    loadPlaylist();
  }

  void previousPage() {
    if (currentPage == 0) return;

    setState(() {
      currentPage--;
    });

    loadPlaylist();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('My Playlist'),
      ),
      body: Column(
        children: [
          Expanded(
            child: loading
                ? const Center(
                    child: CircularProgressIndicator(),
                  )
                : songs.isEmpty
                    ? const Center(
                        child: Text('Your playlist is empty'),
                      )
                    : ListView.builder(
                        itemCount: songs.length,
                        itemBuilder: (context, index) {
                          final song = songs[index];

                          return ListTile(
                            title: Text(song.name),
                            subtitle: Text(song.artist.name),
                            trailing: IconButton(
                              icon: const Icon(Icons.delete),
                              tooltip: 'Remove from playlist',
                              onPressed: () => handleDelete(song),
                            ),
                          );
                        },
                      ),
          ),

          Padding(
            padding: const EdgeInsets.all(16),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                FilledButton(
                  onPressed: currentPage > 0 && !loading
                      ? previousPage
                      : null,
                  child: const Text('Previous'),
                ),

                const SizedBox(width: 16),

                Text('Page ${currentPage + 1}'),

                const SizedBox(width: 16),

                FilledButton(
                  onPressed: hasNextPage && !loading
                      ? nextPage
                      : null,
                  child: const Text('Next'),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
