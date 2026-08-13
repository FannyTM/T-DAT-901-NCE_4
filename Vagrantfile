Vagrant.configure("2") do |config|
  config.vm.box = "debian/bookworm64"
  config.vm.define "k3s-master" do |master|
    master.vm.hostname = "master"
    master.vm.network "private_network", ip: "192.168.56.110"
    master.vm.synced_folder ".", "/vagrant", type: "nfs", nfs_version: 4
    master.vm.provider "libvirt" do |libvirt|
      libvirt.memory = 4096
      libvirt.cpus = 6
    end
    master.vm.provision "ansible" do |ansible|
      ansible.playbook = "./scripts/playbook/playbook.yml"
      ansible.compatibility_mode = "2.0"
    end
  end

  config.vm.define "k3s-agent" do |agent|
    agent.vm.hostname = "agent"
    agent.vm.network "private_network", ip: "192.168.56.111"
    agent.vm.synced_folder "./config-vagrant", "/vagrant", type: "nfs", nfs_version: 4
    agent.vm.provider "libvirt" do |libvirt|
      libvirt.memory = 4096
      libvirt.cpus = 6
    end
    agent.vm.provision "ansible" do |ansible|
      ansible.playbook = "./scripts/playbook/playbook_agent.yml"
      ansible.compatibility_mode = "2.0"
    end
  end
end
