Thousands of expired session files had used up every inode on the disk.

```
df -h /logs                                      # plenty of bytes left
df -i /logs                                      # IUse% is 100%
find /logs/sessions -type f -mmin +1440 | wc -l  # count what you are about to delete
find /logs/sessions -type f -mmin +1440 -delete
```

**Why:** a file needs space for its data and an inode, the record that holds its owner, mode and
location. Many filesystems have a fixed number of inodes, so millions of tiny files can fill a disk
that is nearly empty. Both cases give the same error, "No space left on device", so check `df -h` and
`df -i` together. To stop it from coming back, something must delete expired sessions regularly.
