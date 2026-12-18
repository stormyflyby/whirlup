# Whirlup

Whirlup is a small project I built to help me better keep track of time spent coding.

It stores trackers for projects (or anything else that takes time and has a path on your computer). Each tracker stores a total accumulated time and a directory path.

## Use

This command

```
whirlup create <project-name>
```

creates a tracker for a project. The project's time is set to zero, and the project's path is set to wherever the command was run. The command opens up a code editor, and the terminal that ran the command will begin accumulating time for the project until its process is terminated.

This command

```
whirlup start <project-name>
```

opens a previously created tracker. Just like `create`, it opens a code editor and begins tracking accumulated time. The tracker's time begins at wherever it was last stopped.
