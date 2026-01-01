I want to implement a tools to do checksum of files in a directory and files in subdirectories.

the tool should support multiple checksum algorithms like md5, sha1, sha256, sha512, crc64.

The distinctive feature of the tool is that it should be able to generate checksum of all algorithms in a single run (one read from disk, no duplicate reads due to generating multiple checksums, it saves time), and output the results in a structured format like JSON or CSV.