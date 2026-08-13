sudo apt update && sudo apt upgrade -y
sudo apt install make openssh-server build-essential curl wget -y
sudo apt install python3-pip
wget -O- https://apt.releases.hashicorp.com/gpg | sudo gpg --dearmor -o /usr/share/keyrings/hashicorp-archive-keyring.gpg
echo "deb [signed-by=/usr/share/keyrings/hashicorp-archive-keyring.gpg] https://apt.releases.hashicorp.com $(lsb_release -cs) main" | sudo tee /etc/apt/sources.list.d/hashicorp.list
sudo apt-get install nfs-common nfs-kernel-server -y
sudo apt update && sudo apt install vagrant -y
pipx install --include-deps ansible --force
sudo apt install qemu-kvm libvirt-daemon-system -y
sudo apt-get install libvirt-dev -y
sudo adduser $USER libvirt
sudo echo "export VAGRANT_DEFAULT_PROVIDER=libvirt" >> $HOME/.bashrc
source $HOME/.bashrc
sudo chown $USER:libvirt /var/run/libvirt/libvirt-sock
vagrant plugin install vagrant-libvirt
vagrant box add generic/ubuntu2004 --provider=libvirt
vagrant plugin update vagrant-libvirt
sudo apt-get install nfs-common nfs-kernel-server -y
sudo systemctl restart nfs-kernel-server