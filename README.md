# golang-simple-container
There are six namespaces a process can exist: PID, MNT, NET, UID, IPC, ?UTS?
These namespaces decide what a process can see and access on a machine, essentially defining a container.

Control groups control/limit the amount of resources (memory, io) usable by processes. 


**Namespaces**
/mnt i.e. MNT: the available filesystems on a machine 
reference: https://www.infoq.com/articles/build-a-container-golang/
