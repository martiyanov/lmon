# Ubuntu PPA

Ubuntu inherits new packages from Debian; for an immediate installable build,
upload the `debian/` source package to the maintainer's Launchpad PPA.

1. Replace the maintainer email in `debian/control` and `debian/changelog`.
2. Build a source package for the target Ubuntu release:

   ```sh
   dch -i --newversion 1.57.2-1ubuntu1 "Build for Ubuntu"
   dpkg-buildpackage -S -k<GPG-KEY-ID>
   ```

3. Upload to a PPA (the user must have a Launchpad account and GPG key):

   ```sh
   dput ppa:<launchpad-id>/lmon ../lmon_1.57.2-1ubuntu1_source.changes
   ```

4. Once it is in Ubuntu `universe`, users install with `sudo apt install lmon`.
   Getting it accepted needs an Ubuntu MOTU review; Debian sponsorship is the
   normal first step.

No Launchpad credentials are stored in this repository.
